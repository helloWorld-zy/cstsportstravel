// Package service provides business logic for the Cruise domain.
package service

import (
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CruiseLineService provides business logic for cruise line management.
type CruiseLineService struct {
	repo   *repository.CruiseLineRepository
	logger *zap.Logger
}

// NewCruiseLineService creates a new CruiseLineService.
func NewCruiseLineService(repo *repository.CruiseLineRepository, logger *zap.Logger) *CruiseLineService {
	return &CruiseLineService{repo: repo, logger: logger}
}

// CreateCruiseLineRequest holds the request body for creating a cruise line.
type CreateCruiseLineRequest struct {
	NameCN               string  `json:"name_cn" binding:"required,max=100"`
	NameEN               string  `json:"name_en" binding:"required,max=100"`
	BrandColor           *string `json:"brand_color" binding:"omitempty,len=7"`
	LogoURL              *string `json:"logo_url" binding:"omitempty,max=500"`
	ParentID             *int64  `json:"parent_id"`
	IMONumber            *string `json:"imo_number" binding:"omitempty,max=20"`
	CustomerServicePhone *string `json:"customer_service_phone" binding:"omitempty,max=20"`
	CustomerServiceEmail *string `json:"customer_service_email" binding:"omitempty,max=100,email"`
}

// UpdateCruiseLineRequest holds the request body for updating a cruise line.
type UpdateCruiseLineRequest struct {
	NameCN               *string `json:"name_cn" binding:"omitempty,max=100"`
	NameEN               *string `json:"name_en" binding:"omitempty,max=100"`
	BrandColor           *string `json:"brand_color" binding:"omitempty,len=7"`
	LogoURL              *string `json:"logo_url" binding:"omitempty,max=500"`
	ParentID             *int64  `json:"parent_id"`
	IMONumber            *string `json:"imo_number" binding:"omitempty,max=20"`
	CustomerServicePhone *string `json:"customer_service_phone" binding:"omitempty,max=20"`
	CustomerServiceEmail *string `json:"customer_service_email" binding:"omitempty,max=100,email"`
}

// Create creates a new cruise line with parent hierarchy validation.
func (s *CruiseLineService) Create(tenantID int64, req CreateCruiseLineRequest) (*model.CruiseLine, error) {
	// Validate parent_id if provided (hierarchy: group → brand → sub-brand)
	if req.ParentID != nil {
		parent, err := s.repo.FindByID(tenantID, *req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("parent cruise line %d not found", *req.ParentID)
			}
			return nil, err
		}
		if parent.Status == model.CruiseLineStatusDisabled {
			return nil, fmt.Errorf("parent cruise line %d is disabled", *req.ParentID)
		}
	}

	cl := &model.CruiseLine{
		TenantID:             tenantID,
		NameCN:               req.NameCN,
		NameEN:               req.NameEN,
		BrandColor:           req.BrandColor,
		LogoURL:              req.LogoURL,
		ParentID:             req.ParentID,
		IMONumber:            req.IMONumber,
		CustomerServicePhone: req.CustomerServicePhone,
		CustomerServiceEmail: req.CustomerServiceEmail,
		Status:               model.CruiseLineStatusEnabled,
	}

	if err := s.repo.Create(cl); err != nil {
		s.logger.Error("failed to create cruise line", zap.Error(err))
		return nil, err
	}

	return cl, nil
}

// Update updates an existing cruise line.
func (s *CruiseLineService) Update(tenantID, id int64, req UpdateCruiseLineRequest) (*model.CruiseLine, error) {
	cl, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.NameCN != nil {
		cl.NameCN = *req.NameCN
	}
	if req.NameEN != nil {
		cl.NameEN = *req.NameEN
	}
	if req.BrandColor != nil {
		cl.BrandColor = req.BrandColor
	}
	if req.LogoURL != nil {
		cl.LogoURL = req.LogoURL
	}
	if req.ParentID != nil {
		// Prevent self-reference
		if *req.ParentID == id {
			return nil, fmt.Errorf("cruise line cannot be its own parent")
		}
		// Validate parent exists
		parent, err := s.repo.FindByID(tenantID, *req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("parent cruise line %d not found", *req.ParentID)
			}
			return nil, err
		}
		if parent.Status == model.CruiseLineStatusDisabled {
			return nil, fmt.Errorf("parent cruise line %d is disabled", *req.ParentID)
		}
		cl.ParentID = req.ParentID
	}
	if req.IMONumber != nil {
		cl.IMONumber = req.IMONumber
	}
	if req.CustomerServicePhone != nil {
		cl.CustomerServicePhone = req.CustomerServicePhone
	}
	if req.CustomerServiceEmail != nil {
		cl.CustomerServiceEmail = req.CustomerServiceEmail
	}

	if err := s.repo.Update(cl); err != nil {
		s.logger.Error("failed to update cruise line", zap.Error(err))
		return nil, err
	}

	return cl, nil
}

// Disable performs a soft delete by setting status to disabled.
func (s *CruiseLineService) Disable(tenantID, id int64) error {
	_, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return err
	}
	return s.repo.Delete(tenantID, id)
}

// Get returns a cruise line by ID.
func (s *CruiseLineService) Get(tenantID, id int64) (*model.CruiseLine, error) {
	return s.repo.FindByID(tenantID, id)
}

// List returns a paginated list of cruise lines.
func (s *CruiseLineService) List(tenantID int64, filter repository.CruiseLineFilter) ([]model.CruiseLine, int64, error) {
	return s.repo.List(tenantID, filter)
}
