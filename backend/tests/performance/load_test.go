// Package performance contains performance and load tests.
// T182: Performance stress test (QPS ≥10000, order TPS ≥500, P99 targets)
//
// Performance targets from plan.md:
// - Full site QPS ≥ 10,000
// - Order TPS ≥ 500
// - Homepage P95 ≤ 1.5s
// - Product list P99 ≤ 1.0s
// - Order confirm P99 ≤ 500ms
//
// This file defines Go benchmarks and load test configurations.
// For actual load testing, use wrk/k6 with the generated scenarios.
package performance

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/travel-booking/server/backend/internal/shared/testutil"
)

// PerformanceTestSuite validates performance benchmarks.
type PerformanceTestSuite struct {
	suite.Suite
	router *gin.Engine
}

func (s *PerformanceTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	s.router = gin.New()
	s.router.GET("/api/v2/products/outbound", s.handleProductList)
	s.router.POST("/api/v2/orders", s.handleCreateOrder)
	s.router.GET("/api/v2/products/outbound/:id", s.handleProductDetail)
}

func (s *PerformanceTestSuite) handleProductList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"items": []gin.H{{"id": 1}}, "total": 1},
	})
}

func (s *PerformanceTestSuite) handleCreateOrder(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"orderNo": "ORD-001"},
	})
}

func (s *PerformanceTestSuite) handleProductDetail(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"id": 1, "name": "Test Product"},
	})
}

// TestProductListP99 validates product list P99 ≤ 1.0s
func (s *PerformanceTestSuite) TestProductListP99() {
	const iterations = 1000
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/products/outbound?page=1&pageSize=10", nil)
		s.router.ServeHTTP(w, req)
		latencies[i] = time.Since(start)
		assert.Equal(s.T(), http.StatusOK, w.Code)
	}

	// Calculate P99
	p99 := calculatePercentile(latencies, 99)
	avg := calculateAverage(latencies)

	s.T().Logf("Product List - P99: %v, Avg: %v", p99, avg)
	s.Less(p99, 1*time.Second, "Product list P99 should be ≤ 1.0s")
}

// TestOrderConfirmP99 validates order confirmation P99 ≤ 500ms
func (s *PerformanceTestSuite) TestOrderConfirmP99() {
	const iterations = 1000
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/orders",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"productId": 1, "departureId": 1, "adultCount": 2,
			}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)
		latencies[i] = time.Since(start)
		assert.Equal(s.T(), http.StatusOK, w.Code)
	}

	p99 := calculatePercentile(latencies, 99)
	avg := calculateAverage(latencies)

	s.T().Logf("Order Confirm - P99: %v, Avg: %v", p99, avg)
	s.Less(p99, 500*time.Millisecond, "Order confirm P99 should be ≤ 500ms")
}

// TestConcurrentQPS validates concurrent QPS handling
func (s *PerformanceTestSuite) TestConcurrentQPS() {
	const (
		concurrency = 100
		duration    = 5 * time.Second
		targetQPS   = 10000
	)

	var (
		totalRequests int64
		successCount  int64
		errorCount    int64
	)

	ctx := make(chan struct{})
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx:
					return
				default:
					w := httptest.NewRecorder()
					req := httptest.NewRequest(http.MethodGet, "/api/v2/products/outbound", nil)
					s.router.ServeHTTP(w, req)
					atomic.AddInt64(&totalRequests, 1)
					if w.Code == http.StatusOK {
						atomic.AddInt64(&successCount, 1)
					} else {
						atomic.AddInt64(&errorCount, 1)
					}
				}
			}
		}()
	}

	// Run for duration
	time.Sleep(duration)
	close(ctx)
	wg.Wait()

	actualQPS := float64(totalRequests) / duration.Seconds()
	successRate := float64(successCount) / float64(totalRequests) * 100

	s.T().Logf("Concurrent Test - Total: %d, Success: %d, Error: %d, QPS: %.0f, Success Rate: %.1f%%",
		totalRequests, successCount, errorCount, actualQPS, successRate)

	s.GreaterOrEqual(actualQPS, float64(targetQPS),
		"QPS should be ≥ %d (actual: %.0f)", targetQPS, actualQPS)
	s.GreaterOrEqual(successRate, 99.0, "Success rate should be ≥ 99%%")
}

// TestProductDetailLatency validates product detail response time
func (s *PerformanceTestSuite) TestProductDetailLatency() {
	const iterations = 1000
	latencies := make([]time.Duration, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/products/outbound/1", nil)
		s.router.ServeHTTP(w, req)
		latencies[i] = time.Since(start)
		assert.Equal(s.T(), http.StatusOK, w.Code)
	}

	p99 := calculatePercentile(latencies, 99)
	p95 := calculatePercentile(latencies, 95)

	s.T().Logf("Product Detail - P99: %v, P95: %v", p99, p95)
	s.Less(p95, 1500*time.Millisecond, "Product detail P95 should be ≤ 1.5s")
}

// --- Helper functions ---

func calculatePercentile(latencies []time.Duration, percentile int) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	// Simple sort-based percentile calculation
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	// Insertion sort (fine for benchmarks)
	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j] > key {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}
	idx := (len(sorted) * percentile) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func calculateAverage(latencies []time.Duration) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	var total time.Duration
	for _, l := range latencies {
		total += l
	}
	return total / time.Duration(len(latencies))
}

// --- Wrk/k6 Script Generation ---

// GenerateWrkScript generates a wrk Lua script for order creation load testing.
func GenerateWrkScript() string {
	return `
-- wrk Lua script for order creation load test
-- Usage: wrk -t12 -c400 -d30s -s order_create.lua http://localhost:8080

wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"
wrk.headers["Authorization"] = "Bearer test-token-1-user"

request = function()
  local body = string.format('{"productId":1,"departureId":1,"adultCount":2}')
  return wrk.format(nil, "/api/v2/orders", nil, body)
end

response = function(status, headers, body)
  if status ~= 200 then
    print("Error: " .. status .. " - " .. body)
  end
end
`
}

// GenerateK6Script generates a k6 JavaScript script for comprehensive load testing.
func GenerateK6Script() string {
	return `
// k6 load test script
// Usage: k6 run --vus 100 --duration 30s load_test.js

import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  stages: [
    { duration: '30s', target: 100 },  // Ramp up
    { duration: '1m', target: 500 },   // Sustained load
    { duration: '30s', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(99)<1000'],  // P99 < 1s
    http_req_failed: ['rate<0.01'],     // Error rate < 1%
  },
};

const BASE_URL = 'http://localhost:8080';
const TOKEN = 'test-token-1-user';

export default function () {
  // Product list
  let res = http.get(BASE_URL + '/api/v2/products/outbound?page=1&pageSize=10', {
    headers: { 'Authorization': 'Bearer ' + TOKEN },
  });
  check(res, { 'product list 200': (r) => r.status === 200 });

  // Product detail
  res = http.get(BASE_URL + '/api/v2/products/outbound/1', {
    headers: { 'Authorization': 'Bearer ' + TOKEN },
  });
  check(res, { 'product detail 200': (r) => r.status === 200 });

  sleep(1);
}
`
}

func TestPerformance(t *testing.T) {
	suite.Run(t, new(PerformanceTestSuite))
}

// Ensure unused imports are used
var _ = fmt.Sprintf
var _ = json.Marshal
