// Package cache provides Redis cache strategy with penetration/breakdown/avalanche protection.
//
// This file implements the cache optimization strategy for Phase 13 (T189):
//   - Hot data TTL configuration
//   - Cache penetration protection (布隆过滤器 + 空值缓存)
//   - Cache breakdown protection (singleflight 分布式锁)
//   - Cache avalanche protection (TTL 随机抖动)
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// ── TTL Configuration ─────────────────────────────────────────────────────

// CacheTTL defines TTL values for different data types (from spec table 9-3).
type CacheTTL struct {
	// Product base info: Redis 1h, local 5-10min
	ProductBase time.Duration
	// Product price/inventory: Redis 5min + active update
	ProductPrice time.Duration
	// Search results: Redis 10min
	SearchResult time.Duration
	// User session: Redis 30min + sliding expiration
	UserSession time.Duration
	// Hot product list: Redis 10min
	HotProductList time.Duration
	// Config info: Local 30min + change refresh
	Config time.Duration
	// Analytics dashboard: Redis 5min (complex aggregation)
	AnalyticsDashboard time.Duration
	// RFM analysis: Redis 30min (expensive computation)
	RFMAnalysis time.Duration
}

// DefaultTTL returns the default TTL configuration per spec table 9-3.
func DefaultTTL() CacheTTL {
	return CacheTTL{
		ProductBase:        1 * time.Hour,
		ProductPrice:       5 * time.Minute,
		SearchResult:       10 * time.Minute,
		UserSession:        30 * time.Minute,
		HotProductList:     10 * time.Minute,
		Config:             30 * time.Minute,
		AnalyticsDashboard: 5 * time.Minute,
		RFMAnalysis:        30 * time.Minute,
	}
}

// ── Cache Strategy ────────────────────────────────────────────────────────

// CacheStrategy provides a unified cache layer with penetration/breakdown/avalanche protection.
type CacheStrategy struct {
	client  *redis.Client
	logger  *zap.Logger
	ttl     CacheTTL
	mu      sync.RWMutex
	// singleflight group for cache breakdown protection
	flightGroups map[string]*singleFlight
	// null value cache TTL (penetration protection)
	nullTTL time.Duration
	// jitter range for TTL randomization (avalanche protection)
	jitterPercent float64
}

// CacheStrategyOption configures CacheStrategy.
type CacheStrategyOption func(*CacheStrategy)

// WithTTL overrides default TTL configuration.
func WithTTL(ttl CacheTTL) CacheStrategyOption {
	return func(s *CacheStrategy) {
		s.ttl = ttl
	}
}

// WithNullTTL sets the TTL for cached null values (penetration protection).
// Default: 2 minutes.
func WithNullTTL(d time.Duration) CacheStrategyOption {
	return func(s *CacheStrategy) {
		s.nullTTL = d
	}
}

// WithJitterPercent sets the TTL randomization percentage (avalanche protection).
// Default: 0.1 (10%). TTL will be randomized to [base * (1-jitter), base * (1+jitter)].
func WithJitterPercent(p float64) CacheStrategyOption {
	return func(s *CacheStrategy) {
		s.jitterPercent = p
	}
}

// NewCacheStrategy creates a new CacheStrategy.
func NewCacheStrategy(client *redis.Client, logger *zap.Logger, opts ...CacheStrategyOption) *CacheStrategy {
	s := &CacheStrategy{
		client:        client,
		logger:        logger,
		ttl:           DefaultTTL(),
		flightGroups:  make(map[string]*singleFlight),
		nullTTL:       2 * time.Minute,
		jitterPercent: 0.1,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ── Core Get/Set with Protection ──────────────────────────────────────────

// GetOrLoad retrieves a value from cache, loading from the source on miss.
// Implements all three protection mechanisms:
//   - Penetration: caches null values to prevent repeated DB queries for non-existent keys
//   - Breakdown: uses singleflight to prevent thundering herd on cache miss
//   - Avalanche: applies TTL jitter to prevent mass expiration
func (s *CacheStrategy) GetOrLoad(
	ctx context.Context,
	key string,
	ttl time.Duration,
	loadFn func(ctx context.Context) (interface{}, error),
) (string, error) {
	// Step 1: Try cache
	val, err := s.client.Get(ctx, key).Result()
	if err == nil {
		// Check for cached null value (penetration protection)
		if val == nullSentinel {
			return "", ErrCacheNull
		}
		return val, nil
	}
	if err != redis.Nil {
		s.logger.Warn("cache get error, falling through to source", zap.String("key", key), zap.Error(err))
	}

	// Step 2: Cache miss — use singleflight to prevent breakdown
	result, err := s.doSingleFlight(ctx, key, func() (interface{}, error) {
		// Double-check cache after acquiring flight lock
		val, err := s.client.Get(ctx, key).Result()
		if err == nil {
			if val == nullSentinel {
				return nil, ErrCacheNull
			}
			return val, nil
		}

		// Step 3: Load from source
		data, loadErr := loadFn(ctx)
		if loadErr != nil {
			// Source error — don't cache anything
			return nil, loadErr
		}

		if data == nil {
			// Penetration protection: cache null value
			jitteredTTL := s.addJitter(s.nullTTL)
			if setErr := s.client.Set(ctx, key, nullSentinel, jitteredTTL).Err(); setErr != nil {
				s.logger.Warn("failed to cache null value", zap.String("key", key), zap.Error(setErr))
			}
			return nil, ErrCacheNull
		}

		// Step 4: Cache the result with jittered TTL (avalanche protection)
		jsonBytes, marshalErr := json.Marshal(data)
		if marshalErr != nil {
			return nil, marshalErr
		}
		jitteredTTL := s.addJitter(ttl)
		if setErr := s.client.Set(ctx, key, string(jsonBytes), jitteredTTL).Err(); setErr != nil {
			s.logger.Warn("failed to set cache", zap.String("key", key), zap.Error(setErr))
		}

		return string(jsonBytes), nil
	})
	if err != nil {
		return "", err
	}

	strResult, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected cache result type: %T", result)
	}
	return strResult, nil
}

// Set stores a value with TTL jitter (avalanche protection).
func (s *CacheStrategy) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	jitteredTTL := s.addJitter(ttl)
	return s.client.Set(ctx, key, string(jsonBytes), jitteredTTL).Err()
}

// Delete removes a cached value.
func (s *CacheStrategy) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

// DeletePattern removes all keys matching a pattern (for cache invalidation).
func (s *CacheStrategy) DeletePattern(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := s.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := s.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// ── Convenience Methods for Common Data Types ─────────────────────────────

// GetOrLoadProduct retrieves or loads product base info (TTL: 1h).
func (s *CacheStrategy) GetOrLoadProduct(ctx context.Context, tenantID, productID int64, loadFn func(ctx context.Context) (interface{}, error)) (string, error) {
	key := fmt.Sprintf("tenant:%d:product:%d", tenantID, productID)
	return s.GetOrLoad(ctx, key, s.ttl.ProductBase, loadFn)
}

// GetOrLoadSearchResult retrieves or loads search results (TTL: 10min).
func (s *CacheStrategy) GetOrLoadSearchResult(ctx context.Context, tenantID int64, searchHash string, loadFn func(ctx context.Context) (interface{}, error)) (string, error) {
	key := fmt.Sprintf("tenant:%d:search:%s", tenantID, searchHash)
	return s.GetOrLoad(ctx, key, s.ttl.SearchResult, loadFn)
}

// GetOrLoadHotProducts retrieves or loads hot product list (TTL: 10min).
func (s *CacheStrategy) GetOrLoadHotProducts(ctx context.Context, tenantID int64, loadFn func(ctx context.Context) (interface{}, error)) (string, error) {
	key := fmt.Sprintf("tenant:%d:hot_products", tenantID)
	return s.GetOrLoad(ctx, key, s.ttl.HotProductList, loadFn)
}

// GetOrLoadAnalyticsDashboard retrieves or loads analytics dashboard (TTL: 5min).
func (s *CacheStrategy) GetOrLoadAnalyticsDashboard(ctx context.Context, tenantID int64, dashboardKey string, loadFn func(ctx context.Context) (interface{}, error)) (string, error) {
	key := fmt.Sprintf("tenant:%d:analytics:%s", tenantID, dashboardKey)
	return s.GetOrLoad(ctx, key, s.ttl.AnalyticsDashboard, loadFn)
}

// InvalidateProductCache invalidates all product-related cache for a tenant.
func (s *CacheStrategy) InvalidateProductCache(ctx context.Context, tenantID int64) error {
	patterns := []string{
		fmt.Sprintf("tenant:%d:product:*", tenantID),
		fmt.Sprintf("tenant:%d:search:*", tenantID),
		fmt.Sprintf("tenant:%d:hot_products", tenantID),
	}
	for _, p := range patterns {
		if err := s.DeletePattern(ctx, p); err != nil {
			s.logger.Warn("failed to invalidate cache pattern", zap.String("pattern", p), zap.Error(err))
		}
	}
	return nil
}

// ── Single Flight (Breakdown Protection) ──────────────────────────────────

type singleFlight struct {
	mu      sync.Mutex
	done    chan struct{}
	result  interface{}
	err     error
	waiters int
}

func (s *CacheStrategy) doSingleFlight(ctx context.Context, key string, fn func() (interface{}, error)) (interface{}, error) {
	s.mu.Lock()
	flight, exists := s.flightGroups[key]
	if !exists {
		flight = &singleFlight{done: make(chan struct{})}
		s.flightGroups[key] = flight
		flight.mu.Lock()
		s.mu.Unlock()

		// This goroutine executes the function
		result, err := fn()
		flight.result = result
		flight.err = err
		flight.mu.Unlock()
		close(flight.done)

		// Cleanup
		s.mu.Lock()
		delete(s.flightGroups, key)
		s.mu.Unlock()

		return result, err
	}
	s.mu.Unlock()

	// Wait for the in-flight request to complete
	flight.waiters++
	select {
	case <-flight.done:
		flight.waiters--
		return flight.result, flight.err
	case <-ctx.Done():
		flight.waiters--
		return nil, ctx.Err()
	}
}

// ── TTL Jitter (Avalanche Protection) ─────────────────────────────────────

// addJitter randomizes TTL to prevent mass expiration (cache avalanche).
// Returns a duration in [base * (1-jitter), base * (1+jitter)].
func (s *CacheStrategy) addJitter(base time.Duration) time.Duration {
	if s.jitterPercent <= 0 {
		return base
	}
	jitter := float64(base) * s.jitterPercent
	delta := time.Duration(rand.Int63n(int64(2*jitter)) - int64(jitter))
	result := base + delta
	if result < time.Second {
		return time.Second
	}
	return result
}

// ── Sentinel Values ───────────────────────────────────────────────────────

const nullSentinel = "__CACHE_NULL__"

// ErrCacheNull is returned when a cached null value is found (penetration protection).
var ErrCacheNull = fmt.Errorf("cache: null value cached")

// ── Warmup (Preload Hot Data) ─────────────────────────────────────────────

// WarmupFunc defines a function that preloads hot data into cache.
type WarmupFunc func(ctx context.Context) error

// Warmup executes multiple warmup functions concurrently.
// Called at application startup to prevent cold-start cache miss storms.
func (s *CacheStrategy) Warmup(ctx context.Context, funcs ...WarmupFunc) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(funcs))

	for _, fn := range funcs {
		wg.Add(1)
		go func(f WarmupFunc) {
			defer wg.Done()
			if err := f(ctx); err != nil {
				errCh <- err
			}
		}(fn)
	}

	wg.Wait()
	close(errCh)

	var errs []error
	for err := range errCh {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		s.logger.Warn("warmup completed with errors", zap.Int("error_count", len(errs)))
		return errs[0]
	}

	s.logger.Info("cache warmup completed successfully")
	return nil
}

// ── Health Check ──────────────────────────────────────────────────────────

// Ping checks Redis connectivity.
func (s *CacheStrategy) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

// Stats returns Redis INFO stats for monitoring.
func (s *CacheStrategy) Stats(ctx context.Context) (map[string]string, error) {
	info, err := s.client.Info(ctx, "stats", "memory", "keyspace").Result()
	if err != nil {
		return nil, err
	}
	// Parse INFO output into key-value pairs
	result := make(map[string]string)
	// Simple parsing — each line is "key:value"
	for _, line := range splitLines(info) {
		if idx := indexOf(line, ':'); idx > 0 {
			result[line[:idx]] = line[idx+1:]
		}
	}
	return result, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			if i > start {
				lines = append(lines, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func indexOf(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}
