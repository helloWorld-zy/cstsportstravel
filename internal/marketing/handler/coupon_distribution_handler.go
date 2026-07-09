package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/repository"
	sharedcache "github.com/travel-booking/server/internal/shared/cache"
	"github.com/travel-booking/server/internal/shared/middleware"
)

// CouponDistributionHandler handles coupon claiming/distribution requests.
type CouponDistributionHandler struct {
	couponRepo *repository.CouponRepository
	claimRepo  *repository.CouponClaimRepository
	db         *gorm.DB
	redis      *redis.Client
	logger     *zap.Logger
}

// NewCouponDistributionHandler creates a new CouponDistributionHandler.
func NewCouponDistributionHandler(
	couponRepo *repository.CouponRepository,
	claimRepo *repository.CouponClaimRepository,
	db *gorm.DB,
	redis *redis.Client,
	logger *zap.Logger,
) *CouponDistributionHandler {
	return &CouponDistributionHandler{
		couponRepo: couponRepo,
		claimRepo:  claimRepo,
		db:         db,
		redis:      redis,
		logger:     logger,
	}
}

// ClaimCoupon handles POST /api/v2/coupons/:id/claim
func (h *CouponDistributionHandler) ClaimCoupon(c *gin.Context) {
	couponID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid coupon ID"})
		return
	}

	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	deviceID := c.GetHeader("X-Device-ID")

	// Find the coupon
	coupon, err := h.couponRepo.FindByID(tenantID, couponID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Coupon not found"})
			return
		}
		h.logger.Error("failed to find coupon", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
		return
	}

	// Check coupon is active
	if !coupon.IsActive() {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrCouponNotActive.Error()})
		return
	}

	// Check coupon is valid now
	if !coupon.IsValidNow() {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrCouponExpired.Error()})
		return
	}

	// Check stock
	if !coupon.HasStock() {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrCouponOutOfStock.Error()})
		return
	}

	// Atomically check and increment per-user claim count via Redis Lua.
	var userClaimCount int64
	if coupon.PerUserLimit > 0 && h.redis != nil {
		newCount, err := h.atomicIncrUserClaim(tenantID, couponID, userID, int64(coupon.PerUserLimit))
		if err != nil {
			h.logger.Error("failed to check user claim limit", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
			return
		}
		if newCount == -1 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrUserClaimLimitReached.Error()})
			return
		}
		userClaimCount = newCount
	} else if coupon.PerUserLimit > 0 {
		// Best-effort fallback when Redis is unavailable.
		count, err := h.claimRepo.CountByUserAndCoupon(tenantID, userID, couponID)
		if err != nil {
			h.logger.Error("failed to count user claims", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
			return
		}
		if int(count) >= coupon.PerUserLimit {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrUserClaimLimitReached.Error()})
			return
		}
		userClaimCount = count + 1
	}

	// Atomically check and increment per-device claim count via Redis Lua.
	var deviceClaimCount int64
	if coupon.PerDeviceLimit != nil && deviceID != "" && h.redis != nil {
		newCount, err := h.atomicIncrDeviceClaim(tenantID, couponID, deviceID, int64(*coupon.PerDeviceLimit))
		if err != nil {
			h.logger.Error("failed to check device claim limit", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
			return
		}
		if newCount == -1 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": domain.ErrDeviceClaimLimitReached.Error()})
			return
		}
		deviceClaimCount = newCount
	}

	// Calculate expiry time for relative validity
	var expiredAt *time.Time
	if coupon.ValidityType == domain.ValidityTypeRelative && coupon.ValidDays != nil {
		exp := time.Now().AddDate(0, 0, *coupon.ValidDays)
		expiredAt = &exp
	} else if coupon.ValidityType == domain.ValidityTypeFixed && coupon.ValidTo != nil {
		expiredAt = coupon.ValidTo
	}

	// Create the claim
	claim := &domain.CouponClaim{
		TenantID:  tenantID,
		CouponID:  couponID,
		UserID:    userID,
		DeviceID:  deviceID,
		Status:    domain.ClaimStatusAvailable,
		ClaimedAt: time.Now(),
		ExpiredAt: expiredAt,
		CreatedAt: time.Now(),
	}

	// Use transaction to ensure atomicity
	err = h.db.Transaction(func(tx *gorm.DB) error {
		// Increment claimed count (atomic check)
		result := tx.Model(&domain.Coupon{}).
			Where("tenant_id = ? AND id = ? AND claimed_count < total_stock", tenantID, couponID).
			Update("claimed_count", gorm.Expr("claimed_count + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrCouponOutOfStock
		}

		// Create claim
		return tx.Create(claim).Error
	})

	if err != nil {
		// Rollback Redis counters if DB claim failed.
		if coupon.PerUserLimit > 0 && h.redis != nil && userClaimCount > 0 {
			if rerr := h.redis.Decr(context.Background(), h.userClaimKey(tenantID, couponID, userID)).Err(); rerr != nil {
				h.logger.Error("failed to rollback user claim counter", zap.Error(rerr))
			}
		}
		if coupon.PerDeviceLimit != nil && deviceID != "" && h.redis != nil && deviceClaimCount > 0 {
			if rerr := h.redis.Decr(context.Background(), h.deviceClaimKey(tenantID, couponID, deviceID)).Err(); rerr != nil {
				h.logger.Error("failed to rollback device claim counter", zap.Error(rerr))
			}
		}
		if err == domain.ErrCouponOutOfStock {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		h.logger.Error("failed to claim coupon", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to claim coupon"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Coupon claimed successfully",
		"data":    claim,
	})
}

// ListCouponCenter handles GET /api/v2/coupons/center
func (h *CouponDistributionHandler) ListCouponCenter(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	coupons, total, err := h.couponRepo.ListActive(tenantID, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list coupon center", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data": gin.H{
			"list":     coupons,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// ListMyCoupons handles GET /api/v2/coupons/mine
func (h *CouponDistributionHandler) ListMyCoupons(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)

	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	claims, total, err := h.claimRepo.ListByUser(tenantID, userID, status, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list user coupons", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data": gin.H{
			"list":     claims,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

// ListAvailableCoupons handles GET /api/v2/coupons/available
// Returns coupons available for a specific order, sorted by discount amount.
func (h *CouponDistributionHandler) ListAvailableCoupons(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)

	orderAmountStr := c.Query("orderAmount")
	orderAmount, _ := strconv.ParseInt(orderAmountStr, 10, 64)

	// Get user's available claims
	claims, _, err := h.claimRepo.ListByUser(tenantID, userID, domain.ClaimStatusAvailable, 1, 100)
	if err != nil {
		h.logger.Error("failed to list available coupons", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Internal server error"})
		return
	}

	type CouponWithDiscount struct {
		ClaimID        int64      `json:"claim_id"`
		CouponID       int64      `json:"coupon_id"`
		CouponName     string     `json:"coupon_name"`
		CouponType     string     `json:"coupon_type"`
		DiscountAmount int64      `json:"discount_amount"`
		MinConsumption int64      `json:"min_consumption"`
		ValidTo        *time.Time `json:"valid_to,omitempty"`
	}

	var result []CouponWithDiscount
	for _, claim := range claims {
		// Check if expired by time
		if claim.IsExpiredByTime() {
			continue
		}

		coupon, err := h.couponRepo.FindByID(tenantID, claim.CouponID)
		if err != nil {
			continue
		}

		// Calculate discount
		discount, err := coupon.CalculateDiscount(orderAmount)
		if err != nil {
			continue // Skip coupons that don't apply
		}

		result = append(result, CouponWithDiscount{
			ClaimID:        claim.ID,
			CouponID:       coupon.ID,
			CouponName:     coupon.CouponName,
			CouponType:     coupon.CouponType,
			DiscountAmount: discount,
			MinConsumption: coupon.MinConsumption,
			ValidTo:        coupon.ValidTo,
		})
	}

	// Sort by discount amount descending (simple bubble sort for small lists)
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].DiscountAmount > result[i].DiscountAmount {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Success",
		"data":    result,
	})
}

// userClaimKey returns the Redis key for per-user coupon claim counting.
func (h *CouponDistributionHandler) userClaimKey(tenantID, couponID, userID int64) string {
	return sharedcache.NewTenantCache(h.redis).Key(tenantID, "coupon", fmt.Sprintf("%d:user:%d:claims", couponID, userID))
}

// deviceClaimKey returns the Redis key for per-device coupon claim counting,
// using the shared tenant cache key format for tenant isolation.
func (h *CouponDistributionHandler) deviceClaimKey(tenantID, couponID int64, deviceID string) string {
	return sharedcache.NewTenantCache(h.redis).Key(tenantID, "coupon", fmt.Sprintf("%d:device:%s:claims", couponID, deviceID))
}

// atomicIncrUserClaim atomically increments the per-user claim counter and enforces the limit.
// Returns the new count, or -1 if the limit has been reached. Uses Redis Lua for atomicity.
func (h *CouponDistributionHandler) atomicIncrUserClaim(tenantID, couponID, userID int64, limit int64) (int64, error) {
	key := h.userClaimKey(tenantID, couponID, userID)
	// TTL matches typical coupon validity window (30 days); counter is best-effort.
	const ttlSeconds = 30 * 24 * 60 * 60
	script := redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local ttl = tonumber(ARGV[2])
		local current = tonumber(redis.call('GET', key) or '0')
		if current >= limit then
			return -1
		end
		local new = redis.call('INCR', key)
		if new == 1 then
			redis.call('EXPIRE', key, ttl)
		end
		return new
	`)
	return script.Run(context.Background(), h.redis, []string{key}, limit, ttlSeconds).Int64()
}

// atomicIncrDeviceClaim atomically increments the per-device claim counter and enforces the limit.
// Returns the new count, or -1 if the limit has been reached. Uses Redis Lua for atomicity.
func (h *CouponDistributionHandler) atomicIncrDeviceClaim(tenantID, couponID int64, deviceID string, limit int64) (int64, error) {
	key := h.deviceClaimKey(tenantID, couponID, deviceID)
	// TTL matches typical coupon validity window (30 days); counter is best-effort.
	const ttlSeconds = 30 * 24 * 60 * 60
	script := redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local ttl = tonumber(ARGV[2])
		local current = tonumber(redis.call('GET', key) or '0')
		if current >= limit then
			return -1
		end
		local new = redis.call('INCR', key)
		if new == 1 then
			redis.call('EXPIRE', key, ttl)
		end
		return new
	`)
	return script.Run(context.Background(), h.redis, []string{key}, limit, ttlSeconds).Int64()
}
