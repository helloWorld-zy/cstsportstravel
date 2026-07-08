// Package service provides business logic for the Payment domain.
//
// This file implements the reconciliation system extension per FR-168, §5.4:
//   - UnionPay reconciliation file download and parsing
//   - Three-way matching (local vs channel vs settlement)
//   - Difference detection and auto-resolution
package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

// ReconciliationRecord represents a reconciliation result.
type ReconciliationRecord struct {
	ID               int64     `json:"id"`
	Date             string    `json:"date"`
	Channel          string    `json:"channel"`
	TotalOrders      int       `json:"total_orders"`
	MatchedCount     int       `json:"matched_count"`
	MismatchedCount  int       `json:"mismatched_count"`
	ChannelOnlyCount int       `json:"channel_only_count"`
	LocalOnlyCount   int       `json:"local_only_count"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// ReconciliationDifference represents a difference found during reconciliation.
type ReconciliationDifference struct {
	ID            int64  `json:"id"`
	RecordID      int64  `json:"record_id"`
	OrderNo       string `json:"order_no"`
	Channel       string `json:"channel"`
	DiffType      string `json:"diff_type"`
	LocalAmount   int64  `json:"local_amount"`
	ChannelAmount int64  `json:"channel_amount"`
	LocalStatus   string `json:"local_status"`
	ChannelStatus string `json:"channel_status"`
	Status        string `json:"status"`
	Resolution    string `json:"resolution"`
}

// StatementProvider downloads a channel settlement statement for a given date.
type StatementProvider interface {
	FetchStatement(channel, date string) (string, error)
}

// UnionPayStatementProvider downloads UnionPay settlement statements via HTTP.
type UnionPayStatementProvider struct {
	baseURL string
	logger  *zap.Logger
}

// NewUnionPayStatementProvider creates a new UnionPay statement provider.
func NewUnionPayStatementProvider(baseURL string, logger *zap.Logger) *UnionPayStatementProvider {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &UnionPayStatementProvider{baseURL: baseURL, logger: logger}
}

// FetchStatement downloads the UnionPay statement for the given date.
func (p *UnionPayStatementProvider) FetchStatement(channel, date string) (string, error) {
	if channel != paymentmodel.ChannelUnionPay {
		return "", fmt.Errorf("unsupported channel: %s", channel)
	}
	if p.baseURL == "" {
		return "", fmt.Errorf("unionpay statement URL not configured")
	}
	u := fmt.Sprintf("%s?date=%s", p.baseURL, url.QueryEscape(date))
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return "", fmt.Errorf("download statement: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %d from statement server", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read statement body: %w", err)
	}
	return string(body), nil
}

// ReconciliationService handles payment reconciliation.
// §5.4: Auto-reconciliation runs daily at 2 AM.
type ReconciliationService struct {
	logger      *zap.Logger
	paymentRepo *paymentrepo.PaymentRepository
	provider    StatementProvider
}

// NewReconciliationService creates a new ReconciliationService.
func NewReconciliationService(logger *zap.Logger, paymentRepo *paymentrepo.PaymentRepository, provider StatementProvider) *ReconciliationService {
	if paymentRepo == nil {
		panic("paymentRepo is required")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ReconciliationService{logger: logger, paymentRepo: paymentRepo, provider: provider}
}

// ReconcileInput holds parameters for a reconciliation run.
type ReconcileInput struct {
	Date    string `json:"date"`    // YYYY-MM-DD
	Channel string `json:"channel"` // alipay/wechat/unionpay, empty = unionpay
}

// ReconcileResult holds the result of a reconciliation run.
type ReconcileResult struct {
	Date        string                     `json:"date"`
	Summary     ReconciliationRecord       `json:"summary"`
	Differences []ReconciliationDifference `json:"differences"`
}

// RunReconciliation executes the reconciliation process.
// §5.4.1: Six-step process: download → parse → load local → match → mark differences → archive.
func (s *ReconciliationService) RunReconciliation(ctx context.Context, tenantID int64, input ReconcileInput) (*ReconcileResult, error) {
	if input.Date == "" {
		return nil, fmt.Errorf("date is required")
	}
	channel := input.Channel
	if channel == "" {
		channel = paymentmodel.ChannelUnionPay
	}

	s.logger.Info("starting reconciliation",
		zap.String("date", input.Date),
		zap.String("channel", channel),
	)

	if s.provider == nil {
		return nil, fmt.Errorf("statement provider not configured")
	}

	content, err := s.provider.FetchStatement(channel, input.Date)
	if err != nil {
		return nil, fmt.Errorf("download statement: %w", err)
	}

	var channelRecords []ChannelRecord
	switch channel {
	case paymentmodel.ChannelUnionPay:
		channelRecords, err = s.ParseUnionPayStatement(content)
		if err != nil {
			return nil, fmt.Errorf("parse statement: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported channel: %s", channel)
	}

	localPayments, err := s.paymentRepo.FindPaidPaymentsByDate(ctx, tenantID, input.Date, channel)
	if err != nil {
		return nil, fmt.Errorf("load local payments: %w", err)
	}
	localRecords := paymentsToChannelRecords(localPayments)

	summary, diffs := s.ReconcileChannel(channel, channelRecords, localRecords)
	unresolved := s.AutoResolveDifferences(diffs)

	summary.Date = input.Date
	summary.Channel = channel
	summary.Status = "completed"

	autoResolved := len(diffs) - len(unresolved)
	summary.MatchedCount += autoResolved
	summary.MismatchedCount = countMismatches(unresolved)

	record := &paymentmodel.ReconciliationRecord{
		ReconDate:        summary.Date,
		Channel:          summary.Channel,
		TotalOrders:      summary.TotalOrders,
		MatchedCount:     summary.MatchedCount,
		MismatchedCount:  summary.MismatchedCount,
		ChannelOnlyCount: summary.ChannelOnlyCount,
		LocalOnlyCount:   summary.LocalOnlyCount,
		Status:           summary.Status,
	}
	if err := s.paymentRepo.SaveReconciliationRecord(ctx, tenantID, record); err != nil {
		return nil, fmt.Errorf("save reconciliation record: %w", err)
	}

	modelDiffs := diffsToModel(unresolved, record.ID)
	if err := s.paymentRepo.SaveReconciliationDifferences(ctx, tenantID, record.ID, modelDiffs); err != nil {
		return nil, fmt.Errorf("save reconciliation differences: %w", err)
	}

	s.logger.Info("reconciliation completed",
		zap.String("date", input.Date),
		zap.Int64("record_id", record.ID),
		zap.Int("total", summary.TotalOrders),
		zap.Int("matched", summary.MatchedCount),
		zap.Int("differences", len(unresolved)),
	)

	return &ReconcileResult{
		Date:        input.Date,
		Summary:     fromModelRecord(record),
		Differences: fromModelDiffs(modelDiffs),
	}, nil
}

// ParseUnionPayStatement parses a UnionPay settlement file.
// Format: order_no,amount(fen),status,transaction_time,channel_trade_no
func (s *ReconciliationService) ParseUnionPayStatement(content string) ([]ChannelRecord, error) {
	var records []ChannelRecord
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i == 0 && strings.Contains(line, "order_no") {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 3 {
			return nil, fmt.Errorf("invalid statement line %d: %s", i+1, line)
		}
		amount, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid amount at line %d: %w", i+1, err)
		}
		record := ChannelRecord{
			OrderNo: strings.TrimSpace(parts[0]),
			Amount:  amount,
			Status:  strings.TrimSpace(parts[2]),
		}
		if len(parts) >= 4 {
			record.TransactionTime = strings.TrimSpace(parts[3])
		}
		if len(parts) >= 5 {
			record.ChannelTradeNo = strings.TrimSpace(parts[4])
		}
		records = append(records, record)
	}
	return records, nil
}

// ChannelRecord represents a record from a channel settlement file.
type ChannelRecord struct {
	OrderNo         string `json:"order_no"`
	Amount          int64  `json:"amount"` // fen/cents
	Status          string `json:"status"`
	TransactionTime string `json:"transaction_time"`
	ChannelTradeNo  string `json:"channel_trade_no"`
}

// ReconcileChannel performs channel-specific reconciliation.
func (s *ReconciliationService) ReconcileChannel(channel string, channelRecords []ChannelRecord, localRecords []ChannelRecord) (*ReconciliationRecord, []ReconciliationDifference) {
	record := &ReconciliationRecord{
		Date:    time.Now().Format("2006-01-02"),
		Channel: channel,
		Status:  "completed",
	}

	var differences []ReconciliationDifference

	localMap := make(map[string]ChannelRecord)
	for _, r := range localRecords {
		localMap[r.OrderNo] = r
	}

	channelMap := make(map[string]ChannelRecord)
	for _, r := range channelRecords {
		channelMap[r.OrderNo] = r
	}

	for _, cr := range channelRecords {
		record.TotalOrders++
		if lr, exists := localMap[cr.OrderNo]; exists {
			if cr.Amount == lr.Amount {
				record.MatchedCount++
			} else {
				record.MismatchedCount++
				differences = append(differences, ReconciliationDifference{
					OrderNo:       cr.OrderNo,
					Channel:       channel,
					DiffType:      "amount_mismatch",
					LocalAmount:   lr.Amount,
					ChannelAmount: cr.Amount,
					LocalStatus:   lr.Status,
					ChannelStatus: cr.Status,
					Status:        "pending",
				})
			}
		} else {
			record.ChannelOnlyCount++
			differences = append(differences, ReconciliationDifference{
				OrderNo:       cr.OrderNo,
				Channel:       channel,
				DiffType:      "channel_only",
				ChannelAmount: cr.Amount,
				ChannelStatus: cr.Status,
				Status:        "pending",
			})
		}
	}

	for _, lr := range localRecords {
		if _, exists := channelMap[lr.OrderNo]; !exists {
			record.LocalOnlyCount++
			differences = append(differences, ReconciliationDifference{
				OrderNo:     lr.OrderNo,
				Channel:     channel,
				DiffType:    "local_only",
				LocalAmount: lr.Amount,
				LocalStatus: lr.Status,
				Status:      "pending",
			})
		}
	}

	return record, differences
}

// AutoResolveDifferences attempts to auto-resolve small differences.
// §5.4.2: Differences < 0.01 yuan are auto-balanced.
func (s *ReconciliationService) AutoResolveDifferences(differences []ReconciliationDifference) []ReconciliationDifference {
	var unresolved []ReconciliationDifference

	for _, diff := range differences {
		if diff.DiffType == "amount_mismatch" {
			amountDiff := diff.LocalAmount - diff.ChannelAmount
			if amountDiff < 0 {
				amountDiff = -amountDiff
			}
			if amountDiff <= 1 {
				diff.Status = "auto_resolved"
				diff.Resolution = fmt.Sprintf("auto-balanced: difference %d fen", amountDiff)
				s.logger.Info("auto-resolved amount mismatch",
					zap.String("order_no", diff.OrderNo),
					zap.Int64("diff_fen", amountDiff),
				)
				continue
			}
		}
		unresolved = append(unresolved, diff)
	}

	return unresolved
}

func paymentsToChannelRecords(payments []paymentmodel.PaymentTransaction) []ChannelRecord {
	records := make([]ChannelRecord, 0, len(payments))
	for _, p := range payments {
		records = append(records, ChannelRecord{
			OrderNo:        p.PaymentNo,
			Amount:         p.Amount,
			Status:         "success",
			ChannelTradeNo: p.ChannelTradeNo,
		})
	}
	return records
}

func diffsToModel(diffs []ReconciliationDifference, recordID int64) []paymentmodel.ReconciliationDifference {
	modelDiffs := make([]paymentmodel.ReconciliationDifference, len(diffs))
	for i, d := range diffs {
		modelDiffs[i] = paymentmodel.ReconciliationDifference{
			RecordID:      recordID,
			OrderNo:       d.OrderNo,
			Channel:       d.Channel,
			DiffType:      d.DiffType,
			LocalAmount:   d.LocalAmount,
			ChannelAmount: d.ChannelAmount,
			LocalStatus:   d.LocalStatus,
			ChannelStatus: d.ChannelStatus,
			Status:        d.Status,
			Resolution:    d.Resolution,
		}
	}
	return modelDiffs
}

func fromModelRecord(r *paymentmodel.ReconciliationRecord) ReconciliationRecord {
	return ReconciliationRecord{
		ID:               r.ID,
		Date:             r.ReconDate,
		Channel:          r.Channel,
		TotalOrders:      r.TotalOrders,
		MatchedCount:     r.MatchedCount,
		MismatchedCount:  r.MismatchedCount,
		ChannelOnlyCount: r.ChannelOnlyCount,
		LocalOnlyCount:   r.LocalOnlyCount,
		Status:           r.Status,
		CreatedAt:        r.CreatedAt,
	}
}

func fromModelDiffs(diffs []paymentmodel.ReconciliationDifference) []ReconciliationDifference {
	result := make([]ReconciliationDifference, len(diffs))
	for i, d := range diffs {
		result[i] = ReconciliationDifference{
			ID:            d.ID,
			RecordID:      d.RecordID,
			OrderNo:       d.OrderNo,
			Channel:       d.Channel,
			DiffType:      d.DiffType,
			LocalAmount:   d.LocalAmount,
			ChannelAmount: d.ChannelAmount,
			LocalStatus:   d.LocalStatus,
			ChannelStatus: d.ChannelStatus,
			Status:        d.Status,
			Resolution:    d.Resolution,
		}
	}
	return result
}

func countMismatches(diffs []ReconciliationDifference) int {
	var count int
	for _, d := range diffs {
		if d.DiffType == "amount_mismatch" || d.DiffType == "status_mismatch" {
			count++
		}
	}
	return count
}
