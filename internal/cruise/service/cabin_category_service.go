package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CabinCategoryService provides business logic for cabin category management.
type CabinCategoryService struct {
	repo     *repository.CabinCategoryRepository
	shipRepo *repository.CruiseShipRepository
	logger   *zap.Logger
}

// NewCabinCategoryService creates a new CabinCategoryService.
func NewCabinCategoryService(
	repo *repository.CabinCategoryRepository,
	shipRepo *repository.CruiseShipRepository,
	logger *zap.Logger,
) *CabinCategoryService {
	return &CabinCategoryService{repo: repo, shipRepo: shipRepo, logger: logger}
}

// CreateCabinCategoryRequest holds the request body for creating a cabin category.
type CreateCabinCategoryRequest struct {
	CruiseShipID    int64            `json:"cruise_ship_id" binding:"required"`
	Code            string           `json:"code" binding:"required,oneof=INT OCV BAL SUI"`
	SubTypeCode     *string          `json:"sub_type_code" binding:"omitempty,max=5"`
	SubTypeNameCN   *string          `json:"sub_type_name_cn" binding:"omitempty,max=50"`
	SubTypeNameEN   *string          `json:"sub_type_name_en" binding:"omitempty,max=50"`
	NameCN          string           `json:"name_cn" binding:"required,max=50"`
	NameEN          string           `json:"name_en" binding:"required,max=50"`
	MinAreaSQM      float64          `json:"min_area_sqm" binding:"required,gt=0"`
	MaxAreaSQM      float64          `json:"max_area_sqm" binding:"required,gt=0"`
	HasBalcony      bool             `json:"has_balcony"`
	BalconyAreaSQM  *float64         `json:"balcony_area_sqm"`
	HasObstruction  *bool            `json:"has_obstruction"`
	ObstructionType *string          `json:"obstruction_type"`
	MaxOccupancy    int              `json:"max_occupancy" binding:"required,min=1,max=4"`
	BedConfig       json.RawMessage  `json:"bed_config" binding:"required"`
	Facilities      json.RawMessage  `json:"facilities" binding:"required"`
	ViewType        string           `json:"view_type" binding:"required,oneof=none window balcony panoramic"`
	IsAccessible    *bool            `json:"is_accessible"`
	PriceModifier   *float64         `json:"price_modifier" binding:"omitempty,gt=0,lt=2"`
}

// UpdateCabinCategoryRequest holds the request body for updating a cabin category.
type UpdateCabinCategoryRequest struct {
	NameCN          *string          `json:"name_cn" binding:"omitempty,max=50"`
	NameEN          *string          `json:"name_en" binding:"omitempty,max=50"`
	SubTypeNameCN   *string          `json:"sub_type_name_cn" binding:"omitempty,max=50"`
	SubTypeNameEN   *string          `json:"sub_type_name_en" binding:"omitempty,max=50"`
	MinAreaSQM      *float64         `json:"min_area_sqm" binding:"omitempty,gt=0"`
	MaxAreaSQM      *float64         `json:"max_area_sqm" binding:"omitempty,gt=0"`
	HasBalcony      *bool            `json:"has_balcony"`
	BalconyAreaSQM  *float64         `json:"balcony_area_sqm"`
	HasObstruction  *bool            `json:"has_obstruction"`
	ObstructionType *string          `json:"obstruction_type"`
	MaxOccupancy    *int             `json:"max_occupancy" binding:"omitempty,min=1,max=4"`
	BedConfig       json.RawMessage  `json:"bed_config"`
	Facilities      json.RawMessage  `json:"facilities"`
	ViewType        *string          `json:"view_type" binding:"omitempty,oneof=none window balcony panoramic"`
	IsAccessible    *bool            `json:"is_accessible"`
	PriceModifier   *float64         `json:"price_modifier" binding:"omitempty,gt=0,lt=2"`
}

// Create creates a new cabin category.
func (s *CabinCategoryService) Create(tenantID int64, req CreateCabinCategoryRequest) (*model.CabinCategory, error) {
	// Validate ship exists
	ship, err := s.shipRepo.FindByID(tenantID, req.CruiseShipID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cruise ship %d not found", req.CruiseShipID)
		}
		return nil, err
	}
	_ = ship

	if req.MaxAreaSQM < req.MinAreaSQM {
		return nil, fmt.Errorf("max_area_sqm must be >= min_area_sqm")
	}

	cc := &model.CabinCategory{
		TenantID:        tenantID,
		CruiseShipID:    req.CruiseShipID,
		Code:            req.Code,
		SubTypeCode:     req.SubTypeCode,
		SubTypeNameCN:   req.SubTypeNameCN,
		SubTypeNameEN:   req.SubTypeNameEN,
		NameCN:          req.NameCN,
		NameEN:          req.NameEN,
		MinAreaSQM:      req.MinAreaSQM,
		MaxAreaSQM:      req.MaxAreaSQM,
		HasBalcony:      req.HasBalcony,
		BalconyAreaSQM:  req.BalconyAreaSQM,
		HasObstruction:  req.HasObstruction,
		ObstructionType: req.ObstructionType,
		MaxOccupancy:    req.MaxOccupancy,
		BedConfig:       req.BedConfig,
		Facilities:      req.Facilities,
		ViewType:        req.ViewType,
		IsAccessible:    req.IsAccessible,
		PriceModifier:   req.PriceModifier,
	}

	if err := s.repo.Create(cc); err != nil {
		s.logger.Error("failed to create cabin category", zap.Error(err))
		return nil, err
	}

	return cc, nil
}

// Update updates an existing cabin category.
func (s *CabinCategoryService) Update(tenantID, id int64, req UpdateCabinCategoryRequest) (*model.CabinCategory, error) {
	cc, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.NameCN != nil {
		cc.NameCN = *req.NameCN
	}
	if req.NameEN != nil {
		cc.NameEN = *req.NameEN
	}
	if req.SubTypeNameCN != nil {
		cc.SubTypeNameCN = req.SubTypeNameCN
	}
	if req.SubTypeNameEN != nil {
		cc.SubTypeNameEN = req.SubTypeNameEN
	}
	if req.MinAreaSQM != nil {
		cc.MinAreaSQM = *req.MinAreaSQM
	}
	if req.MaxAreaSQM != nil {
		cc.MaxAreaSQM = *req.MaxAreaSQM
	}
	if req.HasBalcony != nil {
		cc.HasBalcony = *req.HasBalcony
	}
	if req.BalconyAreaSQM != nil {
		cc.BalconyAreaSQM = req.BalconyAreaSQM
	}
	if req.HasObstruction != nil {
		cc.HasObstruction = req.HasObstruction
	}
	if req.ObstructionType != nil {
		cc.ObstructionType = req.ObstructionType
	}
	if req.MaxOccupancy != nil {
		cc.MaxOccupancy = *req.MaxOccupancy
	}
	if req.BedConfig != nil {
		cc.BedConfig = req.BedConfig
	}
	if req.Facilities != nil {
		cc.Facilities = req.Facilities
	}
	if req.ViewType != nil {
		cc.ViewType = *req.ViewType
	}
	if req.IsAccessible != nil {
		cc.IsAccessible = req.IsAccessible
	}
	if req.PriceModifier != nil {
		cc.PriceModifier = req.PriceModifier
	}

	if err := s.repo.Update(cc); err != nil {
		s.logger.Error("failed to update cabin category", zap.Error(err))
		return nil, err
	}

	return cc, nil
}

// Get returns a cabin category by ID.
func (s *CabinCategoryService) Get(tenantID, id int64) (*model.CabinCategory, error) {
	return s.repo.FindByID(tenantID, id)
}

// ListByShip returns all cabin categories for a ship.
func (s *CabinCategoryService) ListByShip(tenantID, shipID int64) ([]model.CabinCategory, error) {
	return s.repo.ListByShip(tenantID, shipID)
}

// Delete deletes a cabin category.
func (s *CabinCategoryService) Delete(tenantID, id int64) error {
	return s.repo.Delete(tenantID, id)
}
