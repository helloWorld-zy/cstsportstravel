package service

import (
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CruiseFacilityService provides business logic for cruise facility management.
type CruiseFacilityService struct {
	repo     *repository.CruiseFacilityRepository
	shipRepo *repository.CruiseShipRepository
	logger   *zap.Logger
}

// NewCruiseFacilityService creates a new CruiseFacilityService.
func NewCruiseFacilityService(
	repo *repository.CruiseFacilityRepository,
	shipRepo *repository.CruiseShipRepository,
	logger *zap.Logger,
) *CruiseFacilityService {
	return &CruiseFacilityService{repo: repo, shipRepo: shipRepo, logger: logger}
}

// CreateFacilityRequest holds the request body for creating a facility.
type CreateFacilityRequest struct {
	CruiseShipID        int64   `json:"cruise_ship_id" binding:"required"`
	CategoryCode        string  `json:"category_code" binding:"required,oneof=DIN BAR ENT WEL POL SHO KID OUT PUB MED SVC"`
	NameCN              string  `json:"name_cn" binding:"required,max=100"`
	NameEN              string  `json:"name_en" binding:"required,max=100"`
	DeckLocation        *string `json:"deck_location" binding:"omitempty,max=50"`
	MaxCapacity         *int    `json:"max_capacity"`
	ChargeType          string  `json:"charge_type" binding:"required,oneof=free paid included members_only"`
	ReservationRequired *bool   `json:"reservation_required"`
	AgeRestriction      *string `json:"age_restriction" binding:"omitempty,oneof=all adult_18+ children_only"`
	IsAccessible        *bool   `json:"is_accessible"`
	DescriptionCN       *string `json:"description_cn"`
	DescriptionEN       *string `json:"description_en"`
}

// UpdateFacilityRequest holds the request body for updating a facility.
type UpdateFacilityRequest struct {
	NameCN              *string `json:"name_cn" binding:"omitempty,max=100"`
	NameEN              *string `json:"name_en" binding:"omitempty,max=100"`
	CategoryCode        *string `json:"category_code" binding:"omitempty,oneof=DIN BAR ENT WEL POL SHO KID OUT PUB MED SVC"`
	DeckLocation        *string `json:"deck_location" binding:"omitempty,max=50"`
	MaxCapacity         *int    `json:"max_capacity"`
	ChargeType          *string `json:"charge_type" binding:"omitempty,oneof=free paid included members_only"`
	ReservationRequired *bool   `json:"reservation_required"`
	AgeRestriction      *string `json:"age_restriction" binding:"omitempty,oneof=all adult_18+ children_only"`
	IsAccessible        *bool   `json:"is_accessible"`
	DescriptionCN       *string `json:"description_cn"`
	DescriptionEN       *string `json:"description_en"`
}

// Create creates a new cruise facility.
func (s *CruiseFacilityService) Create(tenantID int64, req CreateFacilityRequest) (*model.CruiseFacility, error) {
	// Validate ship exists
	_, err := s.shipRepo.FindByID(tenantID, req.CruiseShipID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cruise ship %d not found", req.CruiseShipID)
		}
		return nil, err
	}

	f := &model.CruiseFacility{
		TenantID:            tenantID,
		CruiseShipID:        req.CruiseShipID,
		CategoryCode:        req.CategoryCode,
		NameCN:              req.NameCN,
		NameEN:              req.NameEN,
		DeckLocation:        req.DeckLocation,
		MaxCapacity:         req.MaxCapacity,
		ChargeType:          req.ChargeType,
		ReservationRequired: req.ReservationRequired,
		AgeRestriction:      req.AgeRestriction,
		IsAccessible:        req.IsAccessible,
		DescriptionCN:       req.DescriptionCN,
		DescriptionEN:       req.DescriptionEN,
	}

	if err := s.repo.Create(f); err != nil {
		s.logger.Error("failed to create cruise facility", zap.Error(err))
		return nil, err
	}

	return f, nil
}

// Update updates an existing cruise facility.
func (s *CruiseFacilityService) Update(tenantID, id int64, req UpdateFacilityRequest) (*model.CruiseFacility, error) {
	f, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.NameCN != nil {
		f.NameCN = *req.NameCN
	}
	if req.NameEN != nil {
		f.NameEN = *req.NameEN
	}
	if req.CategoryCode != nil {
		f.CategoryCode = *req.CategoryCode
	}
	if req.DeckLocation != nil {
		f.DeckLocation = req.DeckLocation
	}
	if req.MaxCapacity != nil {
		f.MaxCapacity = req.MaxCapacity
	}
	if req.ChargeType != nil {
		f.ChargeType = *req.ChargeType
	}
	if req.ReservationRequired != nil {
		f.ReservationRequired = req.ReservationRequired
	}
	if req.AgeRestriction != nil {
		f.AgeRestriction = req.AgeRestriction
	}
	if req.IsAccessible != nil {
		f.IsAccessible = req.IsAccessible
	}
	if req.DescriptionCN != nil {
		f.DescriptionCN = req.DescriptionCN
	}
	if req.DescriptionEN != nil {
		f.DescriptionEN = req.DescriptionEN
	}

	if err := s.repo.Update(f); err != nil {
		s.logger.Error("failed to update cruise facility", zap.Error(err))
		return nil, err
	}

	return f, nil
}

// Get returns a cruise facility by ID.
func (s *CruiseFacilityService) Get(tenantID, id int64) (*model.CruiseFacility, error) {
	return s.repo.FindByID(tenantID, id)
}

// List returns a paginated list of facilities.
func (s *CruiseFacilityService) List(tenantID int64, filter repository.CruiseFacilityFilter) ([]model.CruiseFacility, int64, error) {
	return s.repo.List(tenantID, filter)
}

// Delete deletes a cruise facility.
func (s *CruiseFacilityService) Delete(tenantID, id int64) error {
	return s.repo.Delete(tenantID, id)
}
