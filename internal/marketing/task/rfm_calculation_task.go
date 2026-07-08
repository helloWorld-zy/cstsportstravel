// Package task handles Asynq scheduled tasks for the analytics module.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

const (
	// TaskTypeRFMCalculation is the Asynq task type for RFM calculation.
	TaskTypeRFMCalculation = "analytics:rfm_calculation"

	// RFM lookback window in days.
	rfmLookbackDays = 90
)

// RFMCalculationPayload is the payload for the RFM calculation task.
type RFMCalculationPayload struct {
	TenantID int64  `json:"tenant_id"`
	Date     string `json:"date"` // YYYY-MM-DD format
}

// RFMCalculationTask handles daily batch calculation of user RFM scores.
// RFM = Recency (days since last order) / Frequency (90-day order count) / Monetary (90-day spend)
type RFMCalculationTask struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewRFMCalculationTask creates a new RFMCalculationTask.
func NewRFMCalculationTask(db *gorm.DB, logger *zap.Logger) *RFMCalculationTask {
	return &RFMCalculationTask{db: db, logger: logger}
}

// ProcessTask implements the Asynq task handler interface.
func (t *RFMCalculationTask) ProcessTask(ctx context.Context, task *asynq.Task) error {
	var payload RFMCalculationPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	now, err := time.Parse("2006-01-02", payload.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	t.logger.Info("starting RFM calculation",
		zap.Int64("tenant_id", payload.TenantID),
		zap.String("date", payload.Date),
	)

	// Step 1: Calculate raw R/F/M values for each user
	type UserMetrics struct {
		UserID           int64
		LastOrderDate    string `gorm:"column:last_order_date"`
		Frequency90D     int    `gorm:"column:frequency_90d"`
		MonetaryCents90D int64  `gorm:"column:monetary_cents_90d"`
	}

	var metrics []UserMetrics
	lookbackDate := now.AddDate(0, 0, -rfmLookbackDays)

	err = t.db.WithContext(ctx).Table("orders").
		Select(`
			user_id,
			MAX(created_at) as last_order_date,
			COUNT(*) as frequency_90d,
			COALESCE(SUM(paid_amount_cents), 0) as monetary_cents_90d
		`).
		Where("tenant_id = ? AND created_at >= ? AND status IN ('paid', 'completed', 'refunded') AND deleted_at IS NULL",
			payload.TenantID, lookbackDate).
		Group("user_id").
		Scan(&metrics).Error
	if err != nil {
		return fmt.Errorf("query user metrics: %w", err)
	}

	if len(metrics) == 0 {
		t.logger.Info("no users with orders found for RFM calculation")
		return nil
	}

	// Step 2: Calculate R/F/M scores (quintile-based 1-5)
	rValues := make([]int, len(metrics))
	fValues := make([]int, len(metrics))
	mValues := make([]int, len(metrics))

	for i, m := range metrics {
		lastDate, err := parseDateTime(m.LastOrderDate)
		if err != nil {
			t.logger.Warn("failed to parse last order date", zap.String("value", m.LastOrderDate), zap.Error(err))
			continue
		}
		rValues[i] = int(now.Sub(lastDate).Hours() / 24)
		fValues[i] = m.Frequency90D
		mValues[i] = int(m.MonetaryCents90D)
	}

	rScores := calculateQuintileScores(rValues, true)  // Lower recency = better (inverted)
	fScores := calculateQuintileScores(fValues, false)  // Higher frequency = better
	mScores := calculateQuintileScores(mValues, false)  // Higher monetary = better

	// Step 3: Calculate segments and upsert records
	for i, m := range metrics {
		rScore := rScores[i]
		fScore := fScores[i]
		mScore := mScores[i]
		segment := classifyRFMSegment(rScore, fScore, mScore)
		lastDate, err := parseDateTime(m.LastOrderDate)
		if err != nil {
			t.logger.Warn("failed to parse last order date", zap.String("value", m.LastOrderDate), zap.Error(err))
			continue
		}
		recencyDays := int(now.Sub(lastDate).Hours() / 24)

		record := domain.UserRFM{
			TenantID:         payload.TenantID,
			UserID:           m.UserID,
			RecencyDays:      recencyDays,
			Frequency90D:     m.Frequency90D,
			MonetaryCents90D: m.MonetaryCents90D,
			RScore:           rScore,
			FScore:           fScore,
			MScore:           mScore,
			Segment:          segment,
			CalculatedAt:     now,
		}

		err = t.db.WithContext(ctx).
			Where("tenant_id = ? AND user_id = ?", payload.TenantID, m.UserID).
			Assign(record).
			FirstOrCreate(&domain.UserRFM{}).Error
		if err != nil {
			t.logger.Error("failed to upsert RFM record",
				zap.Int64("user_id", m.UserID),
				zap.Error(err),
			)
			continue
		}
	}

	t.logger.Info("RFM calculation completed",
		zap.Int64("tenant_id", payload.TenantID),
		zap.Int("user_count", len(metrics)),
	)
	return nil
}

func parseDateTime(v string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("parse datetime: %s", v)
}

// calculateQuintileScores assigns 1-5 scores based on quintile distribution.
// inverted=true means lower values get higher scores (e.g., recency).
func calculateQuintileScores(values []int, inverted bool) []int {
	if len(values) == 0 {
		return nil
	}

	// Copy and sort
	sorted := make([]int, len(values))
	copy(sorted, values)
	quicksort(sorted)

	n := len(sorted)
	thresholds := make([]int, 4)
	for i := 0; i < 4; i++ {
		idx := (i + 1) * n / 5
		if idx >= n {
			idx = n - 1
		}
		thresholds[i] = sorted[idx]
	}

	scores := make([]int, n)
	for i, v := range values {
		score := 1
		for j := 0; j < 4; j++ {
			if v > thresholds[j] {
				score = j + 2
			}
		}
		if inverted {
			score = 6 - score
		}
		scores[i] = score
	}
	return scores
}

// classifyRFMSegment classifies a user into high/medium/low value segment.
// High value: R≥4 and F≥4 and M≥4
// Medium value: R≥3 and F≥3 and M≥3 (or any 2 of 3 ≥4)
// Low value: everything else
func classifyRFMSegment(r, f, m int) string {
	if r >= 4 && f >= 4 && m >= 4 {
		return domain.RFMSegmentHighValue
	}
	highCount := 0
	if r >= 4 {
		highCount++
	}
	if f >= 4 {
		highCount++
	}
	if m >= 4 {
		highCount++
	}
	if highCount >= 2 || (r >= 3 && f >= 3 && m >= 3) {
		return domain.RFMSegmentMediumValue
	}
	return domain.RFMSegmentLowValue
}

// quicksort sorts an integer slice in ascending order.
func quicksort(arr []int) {
	if len(arr) <= 1 {
		return
	}
	quicksortRange(arr, 0, len(arr)-1)
}

func quicksortRange(arr []int, lo, hi int) {
	if lo >= hi {
		return
	}
	pivot := arr[hi]
	i := lo
	for j := lo; j < hi; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i], arr[hi] = arr[hi], arr[i]
	quicksortRange(arr, lo, i-1)
	quicksortRange(arr, i+1, hi)
}
