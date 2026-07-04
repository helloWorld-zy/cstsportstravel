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

// CruiseShipService provides business logic for cruise ship management.
type CruiseShipService struct {
	shipRepo *repository.CruiseShipRepository
	lineRepo *repository.CruiseLineRepository
	logger   *zap.Logger
}

// NewCruiseShipService creates a new CruiseShipService.
func NewCruiseShipService(
	shipRepo *repository.CruiseShipRepository,
	lineRepo *repository.CruiseLineRepository,
	logger *zap.Logger,
) *CruiseShipService {
	return &CruiseShipService{
		shipRepo: shipRepo,
		lineRepo: lineRepo,
		logger:   logger,
	}
}

// CreateCruiseShipRequest holds the request body for creating a cruise ship.
type CreateCruiseShipRequest struct {
	CruiseLineID      int64    `json:"cruise_line_id" binding:"required"`
	NameCN            string   `json:"name_cn" binding:"required,max=100"`
	NameEN            string   `json:"name_en" binding:"required,max=100"`
	GrossTonnage      int      `json:"gross_tonnage" binding:"required,min=1"`
	PassengerCapacity int      `json:"passenger_capacity" binding:"required,min=1"`
	CrewCount         int      `json:"crew_count" binding:"required,min=1"`
	CabinCount        int      `json:"cabin_count" binding:"required,min=1"`
	MaidenYear        int      `json:"maiden_year" binding:"required,min=1900"`
	DeckCount         int      `json:"deck_count" binding:"required,min=1"`
	LengthMeters      *float64 `json:"length_meters"`
	SpeedKnots        *float64 `json:"speed_knots"`
	PortOfRegistry    *string  `json:"port_of_registry"`
	NeedOnlineCheckin bool     `json:"need_online_checkin"`
	NeedManualTicket  bool     `json:"need_manual_ticket"`
}

// UpdateCruiseShipRequest holds the request body for updating a cruise ship.
type UpdateCruiseShipRequest struct {
	NameCN            *string  `json:"name_cn" binding:"omitempty,max=100"`
	NameEN            *string  `json:"name_en" binding:"omitempty,max=100"`
	GrossTonnage      *int     `json:"gross_tonnage" binding:"omitempty,min=1"`
	PassengerCapacity *int     `json:"passenger_capacity" binding:"omitempty,min=1"`
	CrewCount         *int     `json:"crew_count" binding:"omitempty,min=1"`
	CabinCount        *int     `json:"cabin_count" binding:"omitempty,min=1"`
	MaidenYear        *int     `json:"maiden_year" binding:"omitempty,min=1900"`
	DeckCount         *int     `json:"deck_count" binding:"omitempty,min=1"`
	LengthMeters      *float64 `json:"length_meters"`
	SpeedKnots        *float64 `json:"speed_knots"`
	PortOfRegistry    *string  `json:"port_of_registry"`
	Status            *string  `json:"status" binding:"omitempty,oneof=active dry_dock decommissioned building"`
}

// UpdateCheckinConfigRequest holds the request body for updating check-in configuration.
type UpdateCheckinConfigRequest struct {
	NeedOnlineCheckin bool `json:"need_online_checkin"`
	NeedManualTicket  bool `json:"need_manual_ticket"`
}

// UpdateProfileRequest holds the request body for updating ship profile display fields.
type UpdateProfileRequest struct {
	HeroMedia         json.RawMessage `json:"hero_media"`
	CompanyBackground *string         `json:"company_background"`
	Highlights        json.RawMessage `json:"highlights"`
	PromoHeadline     *string         `json:"promo_headline" binding:"omitempty,max=100"`
	PromoSubheadline  *string         `json:"promo_subheadline" binding:"omitempty,max=200"`
	DeckPlanURL       *string         `json:"deck_plan_url" binding:"omitempty,max=500"`
}

// Create creates a new cruise ship.
func (s *CruiseShipService) Create(tenantID int64, req CreateCruiseShipRequest) (*model.CruiseShip, error) {
	// Validate cruise line exists
	line, err := s.lineRepo.FindByID(tenantID, req.CruiseLineID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cruise line %d not found", req.CruiseLineID)
		}
		return nil, err
	}
	if line.Status == model.CruiseLineStatusDisabled {
		return nil, fmt.Errorf("cruise line %d is disabled", req.CruiseLineID)
	}

	ship := &model.CruiseShip{
		TenantID:          tenantID,
		CruiseLineID:      req.CruiseLineID,
		NameCN:            req.NameCN,
		NameEN:            req.NameEN,
		GrossTonnage:      req.GrossTonnage,
		PassengerCapacity: req.PassengerCapacity,
		CrewCount:         req.CrewCount,
		CabinCount:        req.CabinCount,
		MaidenYear:        req.MaidenYear,
		DeckCount:         req.DeckCount,
		LengthMeters:      req.LengthMeters,
		SpeedKnots:        req.SpeedKnots,
		PortOfRegistry:    req.PortOfRegistry,
		Status:            model.CruiseShipStatusActive,
		NeedOnlineCheckin: req.NeedOnlineCheckin,
		NeedManualTicket:  req.NeedManualTicket,
	}

	if err := s.shipRepo.Create(ship); err != nil {
		s.logger.Error("failed to create cruise ship", zap.Error(err))
		return nil, err
	}

	return ship, nil
}

// Update updates an existing cruise ship.
func (s *CruiseShipService) Update(tenantID, id int64, req UpdateCruiseShipRequest) (*model.CruiseShip, error) {
	ship, err := s.shipRepo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.NameCN != nil {
		ship.NameCN = *req.NameCN
	}
	if req.NameEN != nil {
		ship.NameEN = *req.NameEN
	}
	if req.GrossTonnage != nil {
		ship.GrossTonnage = *req.GrossTonnage
	}
	if req.PassengerCapacity != nil {
		ship.PassengerCapacity = *req.PassengerCapacity
	}
	if req.CrewCount != nil {
		ship.CrewCount = *req.CrewCount
	}
	if req.CabinCount != nil {
		ship.CabinCount = *req.CabinCount
	}
	if req.MaidenYear != nil {
		ship.MaidenYear = *req.MaidenYear
	}
	if req.DeckCount != nil {
		ship.DeckCount = *req.DeckCount
	}
	if req.LengthMeters != nil {
		ship.LengthMeters = req.LengthMeters
	}
	if req.SpeedKnots != nil {
		ship.SpeedKnots = req.SpeedKnots
	}
	if req.PortOfRegistry != nil {
		ship.PortOfRegistry = req.PortOfRegistry
	}
	if req.Status != nil {
		ship.Status = *req.Status
	}

	if err := s.shipRepo.Update(ship); err != nil {
		s.logger.Error("failed to update cruise ship", zap.Error(err))
		return nil, err
	}

	return ship, nil
}

// UpdateCheckinConfig updates the check-in configuration for a ship.
func (s *CruiseShipService) UpdateCheckinConfig(tenantID, id int64, req UpdateCheckinConfigRequest) error {
	ship, err := s.shipRepo.FindByID(tenantID, id)
	if err != nil {
		return err
	}

	ship.NeedOnlineCheckin = req.NeedOnlineCheckin
	ship.NeedManualTicket = req.NeedManualTicket

	return s.shipRepo.Update(ship)
}

// UpdateProfile updates only the profile display fields of a cruise ship.
// This is independent from basic CRUD to prevent operators from accidentally modifying core data.
func (s *CruiseShipService) UpdateProfile(tenantID, id int64, req UpdateProfileRequest) error {
	_, err := s.shipRepo.FindByID(tenantID, id)
	if err != nil {
		return err
	}

	updates := make(map[string]interface{})

	if req.HeroMedia != nil {
		updates["hero_media"] = req.HeroMedia
	}
	if req.CompanyBackground != nil {
		updates["company_background"] = *req.CompanyBackground
	}
	if req.Highlights != nil {
		updates["highlights"] = req.Highlights
	}
	if req.PromoHeadline != nil {
		updates["promo_headline"] = *req.PromoHeadline
	}
	if req.PromoSubheadline != nil {
		updates["promo_subheadline"] = *req.PromoSubheadline
	}
	if req.DeckPlanURL != nil {
		updates["deck_plan_url"] = *req.DeckPlanURL
	}

	if len(updates) == 0 {
		return nil
	}

	return s.shipRepo.UpdateProfile(tenantID, id, updates)
}

// Get returns a cruise ship by ID.
func (s *CruiseShipService) Get(tenantID, id int64) (*model.CruiseShip, error) {
	return s.shipRepo.FindByID(tenantID, id)
}

// List returns a paginated list of cruise ships.
func (s *CruiseShipService) List(tenantID int64, filter repository.CruiseShipFilter) ([]model.CruiseShip, int64, error) {
	return s.shipRepo.List(tenantID, filter)
}
