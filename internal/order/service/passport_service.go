// Package service provides business logic for the Order domain.
package service

import (
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/order/repository"
	"github.com/travel-booking/server/internal/shared/encryption"
)

// ErrPassportNotFound indicates the requested passport record does not exist
// (or does not belong to the requesting user/tenant).
var ErrPassportNotFound = errors.New("passport not found")

// PassportService provides business logic for passport info management (R027).
// NameCN, NamePinyin, and PassportNumber are encrypted at rest with AES-256-GCM
// per constitution Principle III, and masked on read using the same convention
// as TravellerService.
type PassportService struct {
	repo      *repository.PassportRepository
	encryptor *encryption.Encryptor
	logger    *zap.Logger
}

// NewPassportService creates a new PassportService.
func NewPassportService(repo *repository.PassportRepository, encryptor *encryption.Encryptor, logger *zap.Logger) *PassportService {
	return &PassportService{repo: repo, encryptor: encryptor, logger: logger}
}

// PassportResponse is the public (masked) representation of a passport record.
type PassportResponse struct {
	ID             int64  `json:"id"`
	NameCN         string `json:"name_cn"`
	NamePinyin     string `json:"name_pinyin"`
	PassportNumber string `json:"passport_number"`
	PassportExpiry string `json:"passport_expiry"`
	IssuePlace     string `json:"issue_place,omitempty"`
	Nationality    string `json:"nationality"`
	Gender         string `json:"gender,omitempty"`
	BirthDate      string `json:"birth_date,omitempty"`
	IsDefault      bool   `json:"is_default"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

// UpsertPassportInput is the input for creating (or, in the future, updating) a passport record.
type UpsertPassportInput struct {
	NameCN         string
	NamePinyin     string
	PassportNumber string
	PassportExpiry string // YYYY-MM-DD
	IssuePlace     string
	Nationality    string
	Gender         string
	BirthDate      string // YYYY-MM-DD, optional
	IsDefault      bool
}

// Create validates and persists a new passport record for the user, encrypting
// sensitive fields before storage.
func (s *PassportService) Create(tenantID, userID int64, in UpsertPassportInput) (*PassportResponse, error) {
	expiry, err := time.Parse("2006-01-02", in.PassportExpiry)
	if err != nil {
		return nil, fmt.Errorf("invalid passport_expiry format, expected YYYY-MM-DD")
	}

	var birthDate *time.Time
	if in.BirthDate != "" {
		bd, err := time.Parse("2006-01-02", in.BirthDate)
		if err != nil {
			return nil, fmt.Errorf("invalid birth_date format, expected YYYY-MM-DD")
		}
		birthDate = &bd
	}

	encNameCN, err := s.encryptor.Encrypt(in.NameCN)
	if err != nil {
		return nil, fmt.Errorf("encrypt name_cn: %w", err)
	}
	encNamePinyin, err := s.encryptor.Encrypt(in.NamePinyin)
	if err != nil {
		return nil, fmt.Errorf("encrypt name_pinyin: %w", err)
	}
	encPassportNo, err := s.encryptor.Encrypt(in.PassportNumber)
	if err != nil {
		return nil, fmt.Errorf("encrypt passport_number: %w", err)
	}

	if in.IsDefault {
		if err := s.repo.ClearDefault(tenantID, userID); err != nil {
			s.logger.Warn("failed to clear default passport flag", zap.Int64("user_id", userID), zap.Error(err))
		}
	}

	passport := &model.PassportInfo{
		TenantID:       tenantID,
		UserID:         userID,
		NameCN:         encNameCN,
		NamePinyin:     encNamePinyin,
		PassportNumber: encPassportNo,
		PassportExpiry: expiry,
		IssuePlace:     in.IssuePlace,
		Nationality:    in.Nationality,
		Gender:         in.Gender,
		BirthDate:      birthDate,
		IsDefault:      in.IsDefault,
		Status:         model.PassportStatusActive,
	}
	if passport.Nationality == "" {
		passport.Nationality = "中国"
	}

	if err := s.repo.Create(passport); err != nil {
		return nil, fmt.Errorf("create passport: %w", err)
	}

	resp := s.toResponse(passport)
	return &resp, nil
}

// List returns all passport records for a user (masked).
func (s *PassportService) List(tenantID, userID int64) ([]PassportResponse, error) {
	passports, err := s.repo.FindByUserID(tenantID, userID)
	if err != nil {
		return nil, err
	}

	result := make([]PassportResponse, 0, len(passports))
	for i := range passports {
		result = append(result, s.toResponse(&passports[i]))
	}
	return result, nil
}

// toResponse converts a model to a masked response, decrypting sensitive fields first.
func (s *PassportService) toResponse(p *model.PassportInfo) PassportResponse {
	resp := PassportResponse{
		ID:             p.ID,
		PassportExpiry: p.PassportExpiry.Format("2006-01-02"),
		IssuePlace:     p.IssuePlace,
		Nationality:    p.Nationality,
		Gender:         p.Gender,
		IsDefault:      p.IsDefault,
		Status:         p.Status,
		CreatedAt:      p.CreatedAt.Format(time.RFC3339),
	}
	if p.BirthDate != nil {
		resp.BirthDate = p.BirthDate.Format("2006-01-02")
	}
	if p.NameCN != "" {
		if name, err := s.encryptor.Decrypt(p.NameCN); err == nil {
			resp.NameCN = response.MaskName(name)
		}
	}
	if p.NamePinyin != "" {
		if name, err := s.encryptor.Decrypt(p.NamePinyin); err == nil {
			resp.NamePinyin = name
		}
	}
	if p.PassportNumber != "" {
		if no, err := s.encryptor.Decrypt(p.PassportNumber); err == nil {
			resp.PassportNumber = response.MaskPassportNo(no)
		}
	}
	return resp
}
