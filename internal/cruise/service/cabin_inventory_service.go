package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
)

const (
	// ReservationTTL is the duration a reservation is held before auto-release.
	ReservationTTL = 30 * time.Minute

	// AsynqTaskReleaseInventory is the Asynq task type for inventory release.
	AsynqTaskReleaseInventory = "cabin:inventory:release"
)

// CabinInventoryService provides business logic for cabin inventory management.
// Uses Redis atomic operations for reservation to prevent overselling.
type CabinInventoryService struct {
	invRepo   *repository.CabinInventoryRepository
	sailRepo  *repository.SailingRepository
	catRepo   *repository.CabinCategoryRepository
	orderRepo *orderrepo.OrderRepository
	rdb       *redis.Client
	logger    *zap.Logger
}

// NewCabinInventoryService creates a new CabinInventoryService.
func NewCabinInventoryService(
	invRepo *repository.CabinInventoryRepository,
	sailRepo *repository.SailingRepository,
	catRepo *repository.CabinCategoryRepository,
	orderRepo *orderrepo.OrderRepository,
	rdb *redis.Client,
	logger *zap.Logger,
) *CabinInventoryService {
	return &CabinInventoryService{
		invRepo:   invRepo,
		sailRepo:  sailRepo,
		catRepo:   catRepo,
		orderRepo: orderRepo,
		rdb:       rdb,
		logger:    logger,
	}
}

// CreateInventoryRequest holds the request body for creating inventory.
type CreateInventoryRequest struct {
	SailingID       int64 `json:"sailing_id" binding:"required"`
	CabinCategoryID int64 `json:"cabin_category_id" binding:"required"`
	TotalCount      int   `json:"total_count" binding:"required,min=1"`
}

// UpdateInventoryRequest holds the request body for updating inventory.
type UpdateInventoryRequest struct {
	TotalCount       *int `json:"total_count" binding:"omitempty,min=0"`
	MaintenanceCount *int `json:"maintenance_count" binding:"omitempty,min=0"`
}

// ReserveRequest holds the request body for reserving inventory.
type ReserveRequest struct {
	SailingID       int64 `json:"sailing_id" binding:"required"`
	CabinCategoryID int64 `json:"cabin_category_id" binding:"required"`
	Count           int   `json:"count" binding:"required,min=1"`
}

// InventoryReleasePayload is the payload for the Asynq delayed task.
type InventoryReleasePayload struct {
	TenantID        int64     `json:"tenant_id"`
	SailingID       int64     `json:"sailing_id"`
	CabinCategoryID int64     `json:"cabin_category_id"`
	Count           int       `json:"count"`
	OrderID         int64     `json:"order_id"`
	CreatedAt       time.Time `json:"created_at"`
}

// Create creates a new inventory record for a (sailing, cabin_category) combination.
func (s *CabinInventoryService) Create(tenantID int64, req CreateInventoryRequest) (*model.CabinInventory, error) {
	// Validate sailing exists
	_, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		return nil, fmt.Errorf("sailing not found: %w", err)
	}

	// Validate cabin category exists
	_, err = s.catRepo.FindByID(tenantID, req.CabinCategoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("cabin category %d not found", req.CabinCategoryID)
		}
		return nil, err
	}

	// Check if already exists
	existing, _ := s.invRepo.FindBySailingAndCategory(tenantID, req.SailingID, req.CabinCategoryID)
	if existing != nil {
		return nil, fmt.Errorf("inventory already exists for sailing=%d, category=%d", req.SailingID, req.CabinCategoryID)
	}

	inv := &model.CabinInventory{
		TenantID:         tenantID,
		SailingID:        req.SailingID,
		CabinCategoryID:  req.CabinCategoryID,
		TotalCount:       req.TotalCount,
		SoldCount:        0,
		ReservedCount:    0,
		MaintenanceCount: 0,
	}

	if err := s.invRepo.Create(inv); err != nil {
		s.logger.Error("failed to create inventory", zap.Error(err))
		return nil, err
	}

	return inv, nil
}

// Get returns inventory for a (sailing, cabin_category) combination.
func (s *CabinInventoryService) Get(tenantID, sailingID, cabinCategoryID int64) (*model.CabinInventory, error) {
	return s.invRepo.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
}

// ListBySailing returns all inventory records for a sailing.
func (s *CabinInventoryService) ListBySailing(tenantID, sailingID int64) ([]model.CabinInventory, error) {
	return s.invRepo.ListBySailing(tenantID, sailingID)
}

// Update updates inventory totals or maintenance count.
func (s *CabinInventoryService) Update(tenantID, sailingID, cabinCategoryID int64, req UpdateInventoryRequest) (*model.CabinInventory, error) {
	inv, err := s.invRepo.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
	if err != nil {
		return nil, err
	}

	if req.TotalCount != nil {
		// Ensure new total doesn't conflict with existing sold/reserved/maintenance
		minRequired := inv.SoldCount + inv.ReservedCount + inv.MaintenanceCount
		if *req.TotalCount < minRequired {
			return nil, fmt.Errorf("total_count (%d) cannot be less than sold+reserved+maintenance (%d)",
				*req.TotalCount, minRequired)
		}
		inv.TotalCount = *req.TotalCount
	}

	if req.MaintenanceCount != nil {
		maxMaintenance := inv.TotalCount - inv.SoldCount - inv.ReservedCount
		if *req.MaintenanceCount > maxMaintenance {
			return nil, fmt.Errorf("maintenance_count (%d) cannot exceed available (%d)",
				*req.MaintenanceCount, maxMaintenance)
		}
		inv.MaintenanceCount = *req.MaintenanceCount
	}

	if err := s.invRepo.Update(inv); err != nil {
		s.logger.Error("failed to update inventory", zap.Error(err))
		return nil, err
	}

	return inv, nil
}

// Reserve reserves cabin inventory with atomic Redis operations.
// Returns the Asynq task payload for 30-minute timeout auto-release.
func (s *CabinInventoryService) Reserve(ctx context.Context, tenantID int64, req ReserveRequest) (*InventoryReleasePayload, error) {
	// Verify sailing is bookable
	sailing, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		return nil, fmt.Errorf("sailing not found: %w", err)
	}
	if !sailing.IsBookable() {
		return nil, fmt.Errorf("sailing is not bookable (status=%s, sales_status=%s)", sailing.Status, sailing.SalesStatus)
	}

	// Atomic reserve
	if err := s.invRepo.ReserveAtomic(ctx, tenantID, req.SailingID, req.CabinCategoryID, req.Count); err != nil {
		return nil, err
	}

	s.logger.Info("inventory reserved",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("sailing_id", req.SailingID),
		zap.Int64("cabin_category_id", req.CabinCategoryID),
		zap.Int("count", req.Count),
	)

	payload := &InventoryReleasePayload{
		TenantID:        tenantID,
		SailingID:       req.SailingID,
		CabinCategoryID: req.CabinCategoryID,
		Count:           req.Count,
	}

	return payload, nil
}

// Release releases reserved inventory (e.g., on cancellation or timeout).
func (s *CabinInventoryService) Release(ctx context.Context, tenantID, sailingID, cabinCategoryID, count int64) error {
	return s.invRepo.ReleaseAtomic(ctx, tenantID, sailingID, cabinCategoryID, int(count))
}

// ConfirmSale moves inventory from reserved to sold (called on payment confirmation).
func (s *CabinInventoryService) ConfirmSale(tenantID, sailingID, cabinCategoryID int64, count int) error {
	return s.invRepo.ConfirmSale(tenantID, sailingID, cabinCategoryID, count)
}

// ReleaseAllBySailing releases all reserved inventory for a sailing (called on sailing cancellation).
func (s *CabinInventoryService) ReleaseAllBySailing(tenantID, sailingID int64) error {
	return s.invRepo.ReleaseAllBySailing(tenantID, sailingID)
}

// ScheduleRelease enqueues an Asynq delayed task for 30-minute auto-release.
// This is called after a successful reservation.
func (s *CabinInventoryService) ScheduleRelease(payload *InventoryReleasePayload) error {
	if payload.CreatedAt.IsZero() {
		payload.CreatedAt = time.Now()
	}
	// Include order_id (or a unique nonce before order is created) so concurrent
	// reservations for the same sailing/category do not overwrite each other.
	reservationID := payload.OrderID
	if reservationID == 0 {
		// R035: use a cryptographically-random nonce to avoid time-based collisions
		// when multiple reservations race before an order ID exists.
		var nonce int64
		_ = binary.Read(rand.Reader, binary.BigEndian, &nonce)
		if nonce == 0 {
			nonce = time.Now().UnixNano()
		}
		reservationID = nonce
	}
	key := fmt.Sprintf("cabin:release_pending:%d:%d:%d:%d", payload.TenantID, payload.SailingID, payload.CabinCategoryID, reservationID)
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	ctx := context.Background()
	if err := s.rdb.Set(ctx, key, data, ReservationTTL).Err(); err != nil {
		return fmt.Errorf("store release task: %w", err)
	}

	s.logger.Info("inventory release scheduled",
		zap.Int64("tenant_id", payload.TenantID),
		zap.Int64("sailing_id", payload.SailingID),
		zap.Int64("cabin_category_id", payload.CabinCategoryID),
		zap.Int("count", payload.Count),
		zap.Duration("ttl", ReservationTTL),
	)

	return nil
}

// ProcessExpiredReservations scans for and releases expired reservations.
// Called by Asynq task handler.
func (s *CabinInventoryService) ProcessExpiredReservations(ctx context.Context) error {
	pattern := "cabin:release_pending:*"
	var cursor uint64
	processed := 0

	for {
		keys, nextCursor, err := s.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			s.logger.Error("redis scan failed", zap.Error(err))
			break
		}

		for _, key := range keys {
			data, err := s.rdb.Get(ctx, key).Result()
			if err != nil {
				continue
			}

			var payload InventoryReleasePayload
			if err := json.Unmarshal([]byte(data), &payload); err != nil {
				s.logger.Error("unmarshal release payload", zap.Error(err), zap.String("key", key))
				s.rdb.Del(ctx, key)
				continue
			}

			if payload.OrderID != 0 {
				order, err := s.orderRepo.FindByIDBasic(context.Background(), 0, payload.OrderID)
				if err == nil {
					switch order.OrderStatus {
					case ordermodel.OrderStatusPaidFull, ordermodel.OrderStatusPendingTravel, ordermodel.OrderStatusPaidDeposit:
						if err := s.invRepo.ConfirmSale(payload.TenantID, payload.SailingID, payload.CabinCategoryID, payload.Count); err != nil {
							s.logger.Error("confirm sale failed",
								zap.Error(err),
								zap.Int64("order_id", payload.OrderID),
							)
							continue
						}
						s.rdb.Del(ctx, key)
						processed++
						continue
					case ordermodel.OrderStatusCancelled:
						if err := s.invRepo.ReleaseAtomic(ctx, payload.TenantID, payload.SailingID, payload.CabinCategoryID, payload.Count); err != nil {
							s.logger.Error("release inventory failed",
								zap.Error(err),
								zap.Int64("order_id", payload.OrderID),
							)
							continue
						}
						s.rdb.Del(ctx, key)
						processed++
						continue
					case ordermodel.OrderStatusPendingPay:
						if time.Since(order.CreatedAt) > ReservationTTL {
							if err := s.invRepo.ReleaseAtomic(ctx, payload.TenantID, payload.SailingID, payload.CabinCategoryID, payload.Count); err != nil {
								s.logger.Error("release inventory failed",
									zap.Error(err),
									zap.Int64("order_id", payload.OrderID),
								)
								continue
							}
							s.rdb.Del(ctx, key)
							processed++
						}
						continue
					}
					continue
				}
			}

			if time.Since(payload.CreatedAt) > ReservationTTL {
				if err := s.invRepo.ReleaseAtomic(ctx, payload.TenantID, payload.SailingID, payload.CabinCategoryID, payload.Count); err != nil {
					s.logger.Error("release inventory failed",
						zap.Error(err),
						zap.Int64("sailing_id", payload.SailingID),
						zap.Int64("cabin_category_id", payload.CabinCategoryID),
					)
					continue
				}
				s.rdb.Del(ctx, key)
				processed++
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	if processed > 0 {
		s.logger.Info("processed expired reservations", zap.Int("count", processed))
	}

	return nil
}
