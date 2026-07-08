package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CabinRoomService provides business logic for cabin room management.
type CabinRoomService struct {
	repo     *repository.CabinRoomRepository
	shipRepo *repository.CruiseShipRepository
	catRepo  *repository.CabinCategoryRepository
	logger   *zap.Logger
}

// NewCabinRoomService creates a new CabinRoomService.
func NewCabinRoomService(
	repo *repository.CabinRoomRepository,
	shipRepo *repository.CruiseShipRepository,
	catRepo *repository.CabinCategoryRepository,
	logger *zap.Logger,
) *CabinRoomService {
	return &CabinRoomService{
		repo:     repo,
		shipRepo: shipRepo,
		catRepo:  catRepo,
		logger:   logger,
	}
}

// CreateCabinRoomRequest holds the request body for creating a cabin room.
type CreateCabinRoomRequest struct {
	CruiseShipID          int64   `json:"cruise_ship_id" binding:"required"`
	CabinCategoryID       int64   `json:"cabin_category_id" binding:"required"`
	RoomNumber            string  `json:"room_number" binding:"required,max=20"`
	DeckLevel             int     `json:"deck_level" binding:"required,min=1"`
	PositionForeAft       *string `json:"position_fore_aft" binding:"omitempty,oneof=fore mid aft"`
	PositionPortStarboard *string `json:"position_port_starboard" binding:"omitempty,oneof=port starboard"`
}

// ImportRoomRow represents a single row from the Excel import.
type ImportRoomRow struct {
	RoomNumber            string  `json:"room_number"`
	CabinCategoryID       int64   `json:"cabin_category_id"`
	DeckLevel             int     `json:"deck_level"`
	PositionForeAft       *string `json:"position_fore_aft"`
	PositionPortStarboard *string `json:"position_port_starboard"`
}

// ImportResult holds the result of a batch import.
type ImportResult struct {
	TotalRows    int      `json:"total_rows"`
	SuccessCount int      `json:"success_count"`
	FailCount    int      `json:"fail_count"`
	Errors       []string `json:"errors,omitempty"`
}

// Create creates a new cabin room.
func (s *CabinRoomService) Create(tenantID int64, req CreateCabinRoomRequest) (*model.CabinRoom, error) {
	// Validate ship exists
	_, err := s.shipRepo.FindByID(tenantID, req.CruiseShipID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cruise ship %d not found", req.CruiseShipID)
		}
		return nil, err
	}

	// Validate category exists and belongs to the same ship
	cat, err := s.catRepo.FindByID(tenantID, req.CabinCategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cabin category %d not found", req.CabinCategoryID)
		}
		return nil, err
	}
	if cat.CruiseShipID != req.CruiseShipID {
		return nil, fmt.Errorf("cabin category %d does not belong to ship %d", req.CabinCategoryID, req.CruiseShipID)
	}

	room := &model.CabinRoom{
		TenantID:              tenantID,
		CruiseShipID:          req.CruiseShipID,
		CabinCategoryID:       req.CabinCategoryID,
		RoomNumber:            req.RoomNumber,
		DeckLevel:             req.DeckLevel,
		PositionForeAft:       req.PositionForeAft,
		PositionPortStarboard: req.PositionPortStarboard,
	}

	if err := s.repo.Create(room); err != nil {
		s.logger.Error("failed to create cabin room", zap.Error(err))
		return nil, err
	}

	return room, nil
}

// Import parses a JSON array of room rows and batch creates them.
// For Excel file parsing, the handler should convert the Excel to JSON rows first.
func (s *CabinRoomService) Import(tenantID, shipID int64, data []byte) (*ImportResult, error) {
	// Validate ship exists
	_, err := s.shipRepo.FindByID(tenantID, shipID)
	if err != nil {
		return nil, fmt.Errorf("cruise ship %d not found", shipID)
	}

	var rows []ImportRoomRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("invalid import data: %w", err)
	}

	result := &ImportResult{
		TotalRows: len(rows),
	}

	var rooms []model.CabinRoom
	var errorMessages []string

	for i, row := range rows {
		// Validate category belongs to ship
		cat, err := s.catRepo.FindByID(tenantID, row.CabinCategoryID)
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: category %d not found", i+1, row.CabinCategoryID))
			result.FailCount++
			continue
		}
		if cat.CruiseShipID != shipID {
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: category %d does not belong to ship %d", i+1, row.CabinCategoryID, shipID))
			result.FailCount++
			continue
		}

		rooms = append(rooms, model.CabinRoom{
			TenantID:              tenantID,
			CruiseShipID:          shipID,
			CabinCategoryID:       row.CabinCategoryID,
			RoomNumber:            row.RoomNumber,
			DeckLevel:             row.DeckLevel,
			PositionForeAft:       row.PositionForeAft,
			PositionPortStarboard: row.PositionPortStarboard,
		})
	}

	if len(rooms) > 0 {
		if err := s.repo.BatchCreate(rooms); err != nil {
			// If batch create fails, report all as failed
			result.FailCount = result.TotalRows
			result.Errors = append(errorMessages, fmt.Sprintf("batch insert failed: %v", err))
			return result, err
		}
		result.SuccessCount = len(rooms)
	}

	result.Errors = errorMessages
	return result, nil
}

// Get returns a cabin room by ID.
func (s *CabinRoomService) Get(tenantID, id int64) (*model.CabinRoom, error) {
	return s.repo.FindByID(tenantID, id)
}

// List returns a paginated list of cabin rooms.
func (s *CabinRoomService) List(tenantID int64, filter repository.CabinRoomFilter) ([]model.CabinRoom, int64, error) {
	return s.repo.List(tenantID, filter)
}

// Delete deletes a cabin room.
func (s *CabinRoomService) Delete(tenantID, id int64) error {
	return s.repo.Delete(tenantID, id)
}

// AssignToOrder assigns a cabin room to an order.
func (s *CabinRoomService) AssignToOrder(tenantID, roomID, orderID int64) (*model.CabinRoom, error) {
	room, err := s.repo.FindByID(tenantID, roomID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cabin room %d not found", roomID)
		}
		return nil, err
	}

	if room.OrderID != nil && *room.OrderID != 0 {
		return nil, fmt.Errorf("cabin room %d is already assigned to order %d", roomID, *room.OrderID)
	}

	room.OrderID = &orderID
	if err := s.repo.Update(room); err != nil {
		s.logger.Error("failed to assign cabin room to order", zap.Error(err))
		return nil, err
	}

	s.logger.Info("cabin room assigned to order",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("room_id", roomID),
		zap.Int64("order_id", orderID),
	)

	return room, nil
}

// ExportJSON exports all rooms for a ship as JSON (for template download).
func (s *CabinRoomService) ExportJSON(tenantID, shipID int64) ([]byte, error) {
	rooms, _, err := s.repo.List(tenantID, repository.CabinRoomFilter{
		CruiseShipID: &shipID,
		PageSize:     10000,
	})
	if err != nil {
		return nil, err
	}

	// Convert to import format
	rows := make([]ImportRoomRow, len(rooms))
	for i, r := range rooms {
		rows[i] = ImportRoomRow{
			RoomNumber:            r.RoomNumber,
			CabinCategoryID:       r.CabinCategoryID,
			DeckLevel:             r.DeckLevel,
			PositionForeAft:       r.PositionForeAft,
			PositionPortStarboard: r.PositionPortStarboard,
		}
	}

	return json.MarshalIndent(rows, "", "  ")
}

// parseID is a helper to convert string ID to int64.
func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
