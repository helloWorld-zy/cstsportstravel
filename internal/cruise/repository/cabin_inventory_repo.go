package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CabinInventoryRepository provides data access for CabinInventory.
// Uses Redis atomic operations for reservation to prevent overselling.
type CabinInventoryRepository struct {
	db     *gorm.DB
	rdb    *redis.Client
	logger *zap.Logger
}

// NewCabinInventoryRepository creates a new CabinInventoryRepository.
// An optional logger can be provided to record Redis rollback failures (R133).
func NewCabinInventoryRepository(db *gorm.DB, rdb *redis.Client, logger ...*zap.Logger) *CabinInventoryRepository {
	log := zap.NewNop()
	if len(logger) > 0 && logger[0] != nil {
		log = logger[0]
	}
	return &CabinInventoryRepository{db: db, rdb: rdb, logger: log}
}

// rollbackRedis attempts to undo a Redis counter change and logs if it fails (R133).
func (r *CabinInventoryRepository) rollbackRedis(ctx context.Context, key string, delta int64) {
	if _, err := r.rdb.IncrBy(ctx, key, delta).Result(); err != nil {
		r.logger.Warn("redis rollback failed: cabin inventory counter may drift",
			zap.String("key", key),
			zap.Int64("delta", delta),
			zap.Error(err),
		)
	}
}
func (r *CabinInventoryRepository) Create(inv *model.CabinInventory) error {
	return r.db.Create(inv).Error
}

// FindBySailingAndCategory returns inventory for a (sailing, cabin_category) combination.
func (r *CabinInventoryRepository) FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID int64) (*model.CabinInventory, error) {
	var inv model.CabinInventory
	err := r.db.Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?",
		tenantID, sailingID, cabinCategoryID).First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// ListBySailing returns all inventory records for a sailing.
func (r *CabinInventoryRepository) ListBySailing(tenantID, sailingID int64) ([]model.CabinInventory, error) {
	var invs []model.CabinInventory
	err := r.db.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
		Order("cabin_category_id ASC").
		Find(&invs).Error
	return invs, err
}

// Update updates a cabin inventory record.
func (r *CabinInventoryRepository) Update(inv *model.CabinInventory) error {
	return r.db.Save(inv).Error
}

// ReserveAtomic atomically increments the reserved_count in Redis and persists to DB.
// Returns error if insufficient available inventory.
// Uses Redis INCRBY for atomicity to prevent overselling.
func (r *CabinInventoryRepository) ReserveAtomic(ctx context.Context, tenantID, sailingID, cabinCategoryID int64, count int) error {
	key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, cabinCategoryID)

	// Use Redis INCRBY for atomic increment
	_, err := r.rdb.IncrBy(ctx, key, int64(count)).Result()
	if err != nil {
		return fmt.Errorf("redis incr: %w", err)
	}

	// Check if we exceeded available inventory
	inv, err := r.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
	if err != nil {
		// Rollback Redis on DB error
		r.rollbackRedis(ctx, key, -int64(count))
		return fmt.Errorf("find inventory: %w", err)
	}

	// The Redis counter tracks additional reservations beyond what's in DB
	// We need to check: available_count >= count (before our reservation)
	// But since we already incremented, check: newVal <= available_count + reserved_count_in_redis_already_held
	// Simpler approach: check DB available_count >= count
	if inv.AvailableCount < count {
		// Rollback Redis
		r.rollbackRedis(ctx, key, -int64(count))
		return fmt.Errorf("insufficient inventory: available=%d, requested=%d", inv.AvailableCount, count)
	}

	// Persist reservation to DB (increment reserved_count)
	result := r.db.Model(&model.CabinInventory{}).
		Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ? AND reserved_count + ? <= total_count - sold_count - maintenance_count",
			tenantID, sailingID, cabinCategoryID, count).
		Updates(map[string]interface{}{
			"reserved_count": gorm.Expr("reserved_count + ?", count),
			"updated_at":     time.Now(),
		})

	if result.Error != nil {
		// Rollback Redis
		r.rollbackRedis(ctx, key, -int64(count))
		return fmt.Errorf("update inventory: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		// Rollback Redis
		r.rollbackRedis(ctx, key, -int64(count))
		return fmt.Errorf("insufficient inventory (concurrent): available for sailing=%d, category=%d", sailingID, cabinCategoryID)
	}

	return nil
}

// ReleaseAtomic atomically decrements the reserved_count in Redis and persists to DB.
// Used when reservation expires or is cancelled.
func (r *CabinInventoryRepository) ReleaseAtomic(ctx context.Context, tenantID, sailingID, cabinCategoryID int64, count int) error {
	key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, cabinCategoryID)

	// Decrement Redis counter (floor at 0)
	_, err := r.rdb.IncrBy(ctx, key, int64(-count)).Result()
	if err != nil {
		return fmt.Errorf("redis decr: %w", err)
	}

	// Ensure Redis counter doesn't go negative
	val, _ := r.rdb.Get(ctx, key).Int64()
	if val < 0 {
		r.rdb.Set(ctx, key, 0, 0)
	}

	// Persist release to DB (decrement reserved_count, floor at 0)
	result := r.db.Model(&model.CabinInventory{}).
		Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?",
			tenantID, sailingID, cabinCategoryID).
		Updates(map[string]interface{}{
			"reserved_count": gorm.Expr("CASE WHEN reserved_count > ? THEN reserved_count - ? ELSE 0 END", count, count),
			"updated_at":     time.Now(),
		})

	if result.Error != nil {
		return fmt.Errorf("update inventory: %w", result.Error)
	}

	return nil
}

// ConfirmSale atomically moves inventory from reserved to sold.
// Called when payment is confirmed.
func (r *CabinInventoryRepository) ConfirmSale(tenantID, sailingID, cabinCategoryID int64, count int) error {
	result := r.db.Model(&model.CabinInventory{}).
		Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ? AND reserved_count >= ?",
			tenantID, sailingID, cabinCategoryID, count).
		Updates(map[string]interface{}{
			"reserved_count": gorm.Expr("reserved_count - ?", count),
			"sold_count":     gorm.Expr("sold_count + ?", count),
			"updated_at":     time.Now(),
		})

	if result.Error != nil {
		return fmt.Errorf("confirm sale: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("insufficient reserved count for sailing=%d, category=%d", sailingID, cabinCategoryID)
	}

	// Clean up Redis counter
	ctx := context.Background()
	key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, cabinCategoryID)
	r.rollbackRedis(ctx, key, -int64(count))

	return nil
}

// ReleaseAllBySailing releases all reserved inventory for a sailing.
// Called when a sailing is cancelled.
func (r *CabinInventoryRepository) ReleaseAllBySailing(tenantID, sailingID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Reset reserved_count to 0 for all cabin categories in this sailing
		result := tx.Model(&model.CabinInventory{}).
			Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
			Updates(map[string]interface{}{
				"reserved_count": 0,
				"updated_at":     time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}

		// Clean up Redis keys
		ctx := context.Background()
		var invs []model.CabinInventory
		if err := tx.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).Find(&invs).Error; err != nil {
			return err
		}
		for _, inv := range invs {
			key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, inv.CabinCategoryID)
			r.rdb.Del(ctx, key)
		}

		return nil
	})
}

// GetReservedFromRedis returns the current reserved count from Redis for a cabin category.
func (r *CabinInventoryRepository) GetReservedFromRedis(ctx context.Context, tenantID, sailingID, cabinCategoryID int64) (int64, error) {
	key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, cabinCategoryID)
	val, err := r.rdb.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return val, err
}
