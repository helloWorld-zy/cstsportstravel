package service

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantQuotaService provides resource quota management with Redis atomic counters.
// Prevents concurrent quota overruns using Redis INCRBY for atomic increment/decrement.
type TenantQuotaService struct {
	quotaRepo *repository.TenantQuotaRepository
	auditSvc  *AuditLogService
	redis     *redis.Client
	logger    *zap.Logger
}

// NewTenantQuotaService creates a new TenantQuotaService.
func NewTenantQuotaService(
	quotaRepo *repository.TenantQuotaRepository,
	auditSvc *AuditLogService,
	redis *redis.Client,
	logger *zap.Logger,
) *TenantQuotaService {
	return &TenantQuotaService{
		quotaRepo: quotaRepo,
		auditSvc:  auditSvc,
		redis:     redis,
		logger:    logger,
	}
}

// QuotaResult holds the result of a quota check.
type QuotaResult struct {
	Type       string `json:"type"`
	Max        int64  `json:"max"`
	Current    int64  `json:"current"`
	Percentage int    `json:"percentage"`
	WarnAt     int    `json:"warn_at"`
}

// GetQuotas returns all quotas for a tenant with current usage.
func (s *TenantQuotaService) GetQuotas(tenantID int64) ([]QuotaResult, error) {
	quotas, err := s.quotaRepo.ListByTenant(tenantID)
	if err != nil {
		return nil, err
	}

	results := make([]QuotaResult, len(quotas))
	for i, q := range quotas {
		// Try to get current value from Redis (more accurate for concurrent ops)
		current := q.CurrentValue
		redisKey := s.redisKey(tenantID, q.QuotaType)
		if val, err := s.redis.Get(context.Background(), redisKey).Int64(); err == nil {
			current = val
		}

		results[i] = QuotaResult{
			Type:       q.QuotaType,
			Max:        q.MaxValue,
			Current:    current,
			Percentage: int(current * 100 / q.MaxValue),
			WarnAt:     q.WarnThresholdPct,
		}
	}
	return results, nil
}

// CheckQuota checks if a quota operation is allowed.
// Returns an error if the quota is exceeded.
func (s *TenantQuotaService) CheckQuota(tenantID int64, quotaType string, delta int64) error {
	quota, err := s.quotaRepo.FindByTenantAndType(tenantID, quotaType)
	if err != nil {
		return fmt.Errorf("quota not found: %w", err)
	}

	// Use Redis atomic counter for concurrent safety
	redisKey := s.redisKey(tenantID, quotaType)

	// Get current value from Redis
	current, err := s.redis.Get(context.Background(), redisKey).Int64()
	if err != nil && err != redis.Nil {
		// Fallback to DB value
		current = quota.CurrentValue
	}

	// Check if adding delta would exceed limit
	if current+delta > quota.MaxValue {
		return fmt.Errorf("quota exceeded: %s usage %d + %d > max %d, please upgrade your plan",
			quotaType, current, delta, quota.MaxValue)
	}

	return nil
}

// IncrementQuota atomically increments a quota counter.
// Uses a Redis Lua script to atomically check the limit and increment,
// preventing concurrent overruns. Syncs the delta to DB asynchronously.
func (s *TenantQuotaService) IncrementQuota(tenantID int64, quotaType string, delta int64) error {
	quota, err := s.quotaRepo.FindByTenantAndType(tenantID, quotaType)
	if err != nil {
		return fmt.Errorf("quota not found: %w", err)
	}

	redisKey := s.redisKey(tenantID, quotaType)

	// Atomic check-and-increment via Lua.
	newVal, err := s.atomicIncrQuota(redisKey, quota.MaxValue, delta)
	if err != nil {
		s.logger.Error("redis lua quota increment failed, falling back to DB",
			zap.String("key", redisKey), zap.Error(err))
		// Fallback: check then DB-level atomic increment.
		if err := s.CheckQuota(tenantID, quotaType, delta); err != nil {
			return err
		}
		_, err := s.quotaRepo.IncrementCurrent(tenantID, quotaType, delta)
		return err
	}
	if newVal == -1 {
		return fmt.Errorf("quota exceeded: %s max %d, please upgrade your plan", quotaType, quota.MaxValue)
	}

	// Sync to DB (async, non-blocking)
	go func() {
		if _, err := s.quotaRepo.IncrementCurrent(tenantID, quotaType, delta); err != nil {
			s.logger.Error("sync quota to DB failed",
				zap.Int64("tenant_id", tenantID),
				zap.String("quota_type", quotaType),
				zap.Error(err))
		}
	}()

	// Check warning threshold
	if quota.MaxValue > 0 {
		pct := int(newVal * 100 / quota.MaxValue)
		if pct >= quota.WarnThresholdPct {
			s.logger.Warn("quota usage reached warning threshold",
				zap.Int64("tenant_id", tenantID),
				zap.String("quota_type", quotaType),
				zap.Int64("current", newVal),
				zap.Int64("max", quota.MaxValue),
				zap.Int("pct", pct))
		}
	}

	return nil
}

// DecrementQuota atomically decrements a quota counter.
func (s *TenantQuotaService) DecrementQuota(tenantID int64, quotaType string, delta int64) error {
	redisKey := s.redisKey(tenantID, quotaType)

	// Atomic decrement in Redis
	_, err := s.redis.DecrBy(context.Background(), redisKey, delta).Result()
	if err != nil {
		s.logger.Error("redis decr failed, falling back to DB",
			zap.String("key", redisKey), zap.Error(err))
		_, err = s.quotaRepo.IncrementCurrent(tenantID, quotaType, -delta)
		return err
	}

	// Sync to DB
	go func() {
		if _, err := s.quotaRepo.IncrementCurrent(tenantID, quotaType, -delta); err != nil {
			s.logger.Error("sync quota to DB failed",
				zap.Int64("tenant_id", tenantID),
				zap.String("quota_type", quotaType),
				zap.Error(err))
		}
	}()

	return nil
}

// AdjustQuota manually adjusts a quota's max value (admin operation).
func (s *TenantQuotaService) AdjustQuota(tenantID int64, quotaType string, newMax int64, reason string, operatorID int64) error {
	quota, err := s.quotaRepo.FindByTenantAndType(tenantID, quotaType)
	if err != nil {
		return fmt.Errorf("quota not found: %w", err)
	}

	beforeMax := quota.MaxValue
	quota.MaxValue = newMax

	if err := s.quotaRepo.Update(quota); err != nil {
		return fmt.Errorf("update quota: %w", err)
	}

	// Audit log
	s.auditSvc.Log(tenantID, model.AuditActionQuotaChange, "tenant_quota", &quota.ID,
		beforeMax, newMax, operatorID, nil, &reason)

	return nil
}

// SyncFromDB initializes Redis counters from DB values.
// Called on service startup or cache miss.
func (s *TenantQuotaService) SyncFromDB(tenantID int64) error {
	quotas, err := s.quotaRepo.ListByTenant(tenantID)
	if err != nil {
		return err
	}

	for _, q := range quotas {
		redisKey := s.redisKey(tenantID, q.QuotaType)
		if err := s.redis.Set(context.Background(), redisKey, q.CurrentValue, 0).Err(); err != nil {
			s.logger.Error("sync quota to redis failed",
				zap.String("key", redisKey), zap.Error(err))
		}
	}
	return nil
}

// redisKey generates the Redis key for a quota counter.
func (s *TenantQuotaService) redisKey(tenantID int64, quotaType string) string {
	return fmt.Sprintf("tenant:%d:quota:%s", tenantID, quotaType)
}

// atomicIncrQuota executes an atomic check-and-increment Lua script.
// Returns the new counter value, or -1 if the operation would exceed the limit.
func (s *TenantQuotaService) atomicIncrQuota(key string, max, delta int64) (int64, error) {
	script := redis.NewScript(`
		local key = KEYS[1]
		local max = tonumber(ARGV[1])
		local delta = tonumber(ARGV[2])
		local current = tonumber(redis.call('GET', key) or '0')
		if current + delta > max then
			return -1
		end
		return redis.call('INCRBY', key, delta)
	`)
	return script.Run(context.Background(), s.redis, []string{key}, max, delta).Int64()
}
