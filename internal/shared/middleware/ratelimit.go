// Package middleware provides rate limiting and circuit breaker middleware.
// Implements 等保三级 application-layer rate limiting requirements.
//
// 等保三级 入侵防范: 接口限流 + 熔断降级 (§10.3.2)
// PRD 表9-1 #17-20: 入侵防范产品 + 异常行为检测
package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

// ────────────────────────────────────────────────────────────────────────────
// Rate Limit Configuration (PRD §10.3.2)
// ────────────────────────────────────────────────────────────────────────────

const (
	// GlobalQPS is the global QPS limit (令牌桶)
	// PRD: 全局 QPS 令牌桶 10,000
	GlobalQPS = 10000

	// PerIPPerMinute is the per-IP rate limit per minute
	// PRD: 单 IP 滑动窗口 100 次/分钟
	PerIPPerMinute = 100

	// PerUserPerMinute is the per-user rate limit per minute
	// PRD: 单用户滑动窗口 60 次/分钟
	PerUserPerMinute = 60

	// LoginPerMinute is the login endpoint rate limit
	// PRD: 登录接口 10 次/分钟
	LoginPerMinute = 10

	// ServiceCallMaxConcurrent is the max concurrent service-to-service calls
	// PRD: 服务间调用限制最大并发 100
	ServiceCallMaxConcurrent = 100
)

// ────────────────────────────────────────────────────────────────────────────
// Sliding Window Rate Limiter (Redis-backed)
// ────────────────────────────────────────────────────────────────────────────

// SlidingWindowLimiter implements a sliding window rate limiter using Redis.
// More accurate than token bucket for per-IP/per-user limits.
type SlidingWindowLimiter struct {
	client     *redis.Client
	keyPrefix  string
	maxReqs    int
	windowSize time.Duration
}

// NewSlidingWindowLimiter creates a new sliding window rate limiter.
func NewSlidingWindowLimiter(client *redis.Client, prefix string, maxReqs int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		client:     client,
		keyPrefix:  prefix,
		maxReqs:    maxReqs,
		windowSize: window,
	}
}

// Allow checks if a request is allowed under the rate limit.
// Returns (allowed, remaining, retryAfter).
func (l *SlidingWindowLimiter) Allow(key string) (bool, int, time.Duration, error) {
	if l.client == nil {
		return true, l.maxReqs, 0, nil
	}

	ctx := context.Background() //nolint:staticcheck
	fullKey := l.keyPrefix + key
	now := time.Now()
	windowStart := now.Add(-l.windowSize)

	// Use Redis sorted set with timestamp as score
	pipe := l.client.Pipeline()

	// Remove expired entries
	pipe.ZRemRangeByScore(ctx, fullKey, "0", fmt.Sprintf("%d", windowStart.UnixMicro()))

	// Count current window entries
	countCmd := pipe.ZCard(ctx, fullKey)

	// Add current request
	pipe.ZAdd(ctx, fullKey, redis.Z{
		Score:  float64(now.UnixMicro()),
		Member: fmt.Sprintf("%d", now.UnixNano()),
	})

	// Set TTL on key
	pipe.Expire(ctx, fullKey, l.windowSize)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, 0, fmt.Errorf("redis pipeline: %w", err)
	}

	count := countCmd.Val()
	remaining := l.maxReqs - int(count)
	if remaining < 0 {
		remaining = 0
	}

	if int(count) >= l.maxReqs {
		// Calculate retry after
		members, _ := l.client.ZRange(ctx, fullKey, 0, 0).Result()
		if len(members) > 0 {
			oldest, _ := l.client.ZScore(ctx, fullKey, members[0]).Result()
			retryAt := time.UnixMicro(int64(oldest)).Add(l.windowSize)
			retryAfter := time.Until(retryAt)
			if retryAfter < 0 {
				retryAfter = 0
			}
			return false, 0, retryAfter, nil
		}
		return false, 0, l.windowSize, nil
	}

	return true, remaining, 0, nil
}

// ────────────────────────────────────────────────────────────────────────────
// Token Bucket Rate Limiter (in-memory, for global QPS)
// ────────────────────────────────────────────────────────────────────────────

// TokenBucketLimiter wraps golang.org/x/time/rate for in-memory rate limiting.
type TokenBucketLimiter struct {
	limiter *rate.Limiter
}

// NewTokenBucketLimiter creates a token bucket rate limiter.
func NewTokenBucketLimiter(qps float64, burst int) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		limiter: rate.NewLimiter(rate.Limit(qps), burst),
	}
}

// Allow checks if a request is allowed.
func (l *TokenBucketLimiter) Allow() bool {
	return l.limiter.Allow()
}

// ────────────────────────────────────────────────────────────────────────────
// Circuit Breaker (§10.3.2 降级策略)
// ────────────────────────────────────────────────────────────────────────────

// CircuitState represents the circuit breaker state.
type CircuitState int

const (
	CircuitClosed   CircuitState = iota // Normal operation
	CircuitOpen                         // Tripped, rejecting requests
	CircuitHalfOpen                     // Testing recovery
)

// CircuitBreaker implements the circuit breaker pattern with 4-level degradation.
// PRD §10.3.2: L1-L4 degradation levels.
type CircuitBreaker struct {
	mu               sync.RWMutex
	state            CircuitState
	failureCount     int
	successCount     int
	failureThreshold int           // Failures before opening
	successThreshold int           // Successes in half-open before closing
	timeout          time.Duration // How long to stay open
	lastFailure      time.Time
	name             string
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(name string, failureThreshold, successThreshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: failureThreshold,
		successThreshold: successThreshold,
		timeout:          timeout,
		name:             name,
	}
}

// Execute runs a function through the circuit breaker.
func (cb *CircuitBreaker) Execute(fn func() error) error {
	if !cb.AllowRequest() {
		return fmt.Errorf("circuit breaker %s is open", cb.name)
	}

	err := fn()
	cb.RecordResult(err)
	return err
}

// AllowRequest checks if the circuit breaker allows a request.
func (cb *CircuitBreaker) AllowRequest() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			// Transition to half-open
			cb.mu.RUnlock()
			cb.mu.Lock()
			cb.state = CircuitHalfOpen
			cb.successCount = 0
			cb.mu.Unlock()
			cb.mu.RLock()
			return true
		}
		return false
	case CircuitHalfOpen:
		return true
	default:
		return true
	}
}

// RecordResult records the result of a request.
func (cb *CircuitBreaker) RecordResult(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failureCount++
		cb.lastFailure = time.Now()

		switch cb.state {
		case CircuitClosed:
			if cb.failureCount >= cb.failureThreshold {
				cb.state = CircuitOpen
			}
		case CircuitHalfOpen:
			cb.state = CircuitOpen
			cb.failureCount = 0
		}
	} else {
		switch cb.state {
		case CircuitHalfOpen:
			cb.successCount++
			if cb.successCount >= cb.successThreshold {
				cb.state = CircuitClosed
				cb.failureCount = 0
				cb.successCount = 0
			}
		case CircuitClosed:
			cb.failureCount = 0
		}
	}
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// ────────────────────────────────────────────────────────────────────────────
// Gin Middleware Functions
// ────────────────────────────────────────────────────────────────────────────

// GlobalRateLimit returns middleware for global QPS limiting (10K QPS).
func GlobalRateLimit(limiter *TokenBucketLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1007,
				"message": "global rate limit exceeded",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// PerIPSlidingWindowRateLimit returns middleware for per-IP rate limiting.
// 100 requests per minute per IP (PRD §10.3.2).
func PerIPSlidingWindowRateLimit(limiter *SlidingWindowLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		allowed, remaining, retryAfter, err := limiter.Allow(key)
		if err != nil {
			// On Redis error, allow request (fail open)
			c.Next()
			return
		}

		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%.0f", retryAfter.Seconds()))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1007,
				"message": "rate limit exceeded, please try again later",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// LoginRateLimit returns middleware for login endpoint rate limiting.
// 10 requests per minute per IP (PRD §10.3.2).
func LoginRateLimit(limiter *SlidingWindowLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "login:" + c.ClientIP()
		allowed, _, retryAfter, err := limiter.Allow(key)
		if err != nil {
			c.Next()
			return
		}

		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%.0f", retryAfter.Seconds()))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1007,
				"message": "login rate limit exceeded, please try again later",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// CircuitBreakerMiddleware returns Gin middleware with circuit breaker.
func CircuitBreakerMiddleware(breaker *CircuitBreaker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !breaker.AllowRequest() {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    1008,
				"message": "service temporarily unavailable",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Degradation Levels (PRD §10.3.2)
// ────────────────────────────────────────────────────────────────────────────

// DegradationLevel represents the system degradation level.
type DegradationLevel int

const (
	DegradationNone DegradationLevel = iota // Normal operation
	DegradationL1                           // 某服务 RT > 2s → 关闭非核心功能
	DegradationL2                           // 错误率 > 10% → 返回缓存/静态页面
	DegradationL3                           // 核心服务不可用 → 仅保留查询
	DegradationL4                           // 错误率 > 50% 持续1min → 熔断
)

// DegradationManager manages system-wide degradation state.
type DegradationManager struct {
	mu    sync.RWMutex
	level DegradationLevel
}

// NewDegradationManager creates a new degradation manager.
func NewDegradationManager() *DegradationManager {
	return &DegradationManager{
		level: DegradationNone,
	}
}

// SetLevel sets the current degradation level.
func (dm *DegradationManager) SetLevel(level DegradationLevel) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.level = level
}

// GetLevel returns the current degradation level.
func (dm *DegradationManager) GetLevel() DegradationLevel {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.level
}

// DegradationMiddleware returns middleware that checks degradation level.
func DegradationMiddleware(dm *DegradationManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		level := dm.GetLevel()

		switch level {
		case DegradationL3:
			// Only allow GET (query) requests
			if c.Request.Method != "GET" {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"code":    1009,
					"message": "system in degraded mode, only read operations allowed",
				})
				c.Abort()
				return
			}
		case DegradationL4:
			// Full circuit breaker
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    1008,
				"message": "system temporarily unavailable",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
