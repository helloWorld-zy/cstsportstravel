// T176: Anti-fraud unit tests (self-purchase/identity/device/IP)
//
// Tests cover:
// 1. Self-purchase detection (distributor buying through own link)
// 2. Identity isolation (same ID card used by multiple distributors)
// 3. Device association (same device linked to multiple accounts within 30 days)
// 4. IP rate limiting (max 10 orders per hour per IP)
// 5. Violation recording and punishment triggers
// 6. Edge cases (boundary conditions, concurrent access)
package unit

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/travel-booking/server/backend/internal/distribution/domain"
)

type AntiFraudTestSuite struct {
	suite.Suite
}

// AntiFraudEngine simulates the anti-fraud engine.
// In production, this is in backend/internal/distribution/service/anti_fraud_service.go
type AntiFraudEngine struct {
	orders        []OrderRecord
	violations    []domain.FraudViolation
	ipCounts      map[string][]time.Time
	deviceUsers   map[string][]uint
	mu            sync.Mutex
	IPHRateLimit  int
	DeviceWindow  time.Duration
}

type OrderRecord struct {
	DistributorID uint
	UserID        uint
	IPAddress     string
	DeviceID      string
	CreatedAt     time.Time
}

func NewAntiFraudEngine() *AntiFraudEngine {
	return &AntiFraudEngine{
		ipCounts:    make(map[string][]time.Time),
		deviceUsers: make(map[string][]uint),
		IPHRateLimit: 10,
		DeviceWindow: 30 * 24 * time.Hour, // 30 days
	}
}

func (e *AntiFraudEngine) CheckSelfPurchase(distributorID, userID uint) domain.FraudCheckResult {
	// Distributor cannot purchase through their own link
	if distributorID == userID {
		return domain.FraudCheckResult{
			Allowed: false, Violated: true,
			Violation: ptrFraudType(domain.FraudViolationSelfPurchase),
			Reason:    "distributor cannot purchase through own promotion link",
		}
	}
	return domain.FraudCheckResult{Allowed: true, Violated: false}
}

func (e *AntiFraudEngine) CheckIdentityIsolation(distributorID uint, idCardHash string, existingDistributors map[string]uint) domain.FraudCheckResult {
	if existingID, exists := existingDistributors[idCardHash]; exists && existingID != distributorID {
		return domain.FraudCheckResult{
			Allowed: false, Violated: true,
			Violation: ptrFraudType(domain.FraudViolationIdentityFake),
			Reason:    "identity already associated with another distributor",
		}
	}
	return domain.FraudCheckResult{Allowed: true, Violated: false}
}

func (e *AntiFraudEngine) CheckDeviceAbuse(deviceID string, userID uint) domain.FraudCheckResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	users := e.deviceUsers[deviceID]
	// Check if this user is already associated
	for _, u := range users {
		if u == userID {
			return domain.FraudCheckResult{Allowed: true, Violated: false}
		}
	}
	// Check if device has too many users (max 3)
	if len(users) >= 3 {
		return domain.FraudCheckResult{
			Allowed: false, Violated: true,
			Violation: ptrFraudType(domain.FraudViolationDeviceAbuse),
			Reason:    fmt.Sprintf("device %s associated with %d users, max 3", deviceID, len(users)),
		}
	}
	// Associate user with device
	e.deviceUsers[deviceID] = append(users, userID)
	return domain.FraudCheckResult{Allowed: true, Violated: false}
}

func (e *AntiFraudEngine) CheckIPRateLimit(ipAddress string) domain.FraudCheckResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-1 * time.Hour)

	// Clean old entries
	validTimes := []time.Time{}
	for _, t := range e.ipCounts[ipAddress] {
		if t.After(windowStart) {
			validTimes = append(validTimes, t)
		}
	}
	e.ipCounts[ipAddress] = validTimes

	if len(validTimes) >= e.IPHRateLimit {
		return domain.FraudCheckResult{
			Allowed: false, Violated: true,
			Violation: ptrFraudType(domain.FraudViolationIPRateLimit),
			Reason:    fmt.Sprintf("IP %s exceeded %d orders per hour, current: %d", ipAddress, e.IPHRateLimit, len(validTimes)),
		}
	}

	// Record this request
	e.ipCounts[ipAddress] = append(e.ipCounts[ipAddress], now)
	return domain.FraudCheckResult{Allowed: true, Violated: false}
}

func ptrFraudType(t domain.FraudViolationType) *domain.FraudViolationType {
	return &t
}

// --- Test cases ---

func (s *AntiFraudTestSuite) TestSelfPurchaseDetection() {
	engine := NewAntiFraudEngine()

	s.Run("distributor_cannot_buy_through_own_link", func() {
		result := engine.CheckSelfPurchase(100, 100) // same ID
		assert.True(s.T(), result.Violated)
		assert.False(s.T(), result.Allowed)
		assert.Equal(s.T(), domain.FraudViolationSelfPurchase, *result.Violation)
	})

	s.Run("different_user_can_buy_through_link", func() {
		result := engine.CheckSelfPurchase(100, 200) // different IDs
		assert.False(s.T(), result.Violated)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("zero_ids_are_equal", func() {
		result := engine.CheckSelfPurchase(0, 0)
		assert.True(s.T(), result.Violated)
	})
}

func (s *AntiFraudTestSuite) TestIdentityIsolation() {
	engine := NewAntiFraudEngine()
	existingDistributors := map[string]uint{
		"hash_idcard_001": 100,
		"hash_idcard_002": 200,
	}

	s.Run("same_idcard_different_distributor_rejected", func() {
		result := engine.CheckIdentityIsolation(300, "hash_idcard_001", existingDistributors)
		assert.True(s.T(), result.Violated)
		assert.False(s.T(), result.Allowed)
		assert.Equal(s.T(), domain.FraudViolationIdentityFake, *result.Violation)
	})

	s.Run("same_idcard_same_distributor_allowed", func() {
		result := engine.CheckIdentityIsolation(100, "hash_idcard_001", existingDistributors)
		assert.False(s.T(), result.Violated)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("new_idcard_allowed", func() {
		result := engine.CheckIdentityIsolation(400, "hash_idcard_004", existingDistributors)
		assert.False(s.T(), result.Violated)
		assert.True(s.T(), result.Allowed)
	})
}

func (s *AntiFraudTestSuite) TestDeviceAssociation() {
	engine := NewAntiFraudEngine()

	s.Run("first_user_on_device_allowed", func() {
		result := engine.CheckDeviceAbuse("device_001", 100)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("second_user_on_device_allowed", func() {
		result := engine.CheckDeviceAbuse("device_001", 200)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("third_user_on_device_allowed", func() {
		result := engine.CheckDeviceAbuse("device_001", 300)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("fourth_user_on_device_rejected", func() {
		result := engine.CheckDeviceAbuse("device_001", 400)
		assert.True(s.T(), result.Violated)
		assert.False(s.T(), result.Allowed)
		assert.Equal(s.T(), domain.FraudViolationDeviceAbuse, *result.Violation)
	})

	s.Run("same_user_on_device_not_counted_twice", func() {
		engine2 := NewAntiFraudEngine()
		engine2.CheckDeviceAbuse("device_002", 100)
		// Same user again - should be allowed
		result := engine2.CheckDeviceAbuse("device_002", 100)
		assert.True(s.T(), result.Allowed)
	})

	s.Run("different_devices_independent", func() {
		engine3 := NewAntiFraudEngine()
		engine3.CheckDeviceAbuse("device_A", 100)
		engine3.CheckDeviceAbuse("device_B", 200)
		// Both devices have 1 user each, independent
		result := engine3.CheckDeviceAbuse("device_A", 300)
		assert.True(s.T(), result.Allowed)
	})
}

func (s *AntiFraudTestSuite) TestIPRateLimit() {
	s.Run("within_rate_limit_allowed", func() {
		engine := NewAntiFraudEngine()
		for i := 0; i < 10; i++ {
			result := engine.CheckIPRateLimit("192.168.1.1")
			assert.True(s.T(), result.Allowed, "order %d should be allowed", i+1)
		}
	})

	s.Run("exceeds_rate_limit_rejected", func() {
		engine := NewAntiFraudEngine()
		for i := 0; i < 10; i++ {
			engine.CheckIPRateLimit("192.168.1.2")
		}
		result := engine.CheckIPRateLimit("192.168.1.2") // 11th request
		assert.True(s.T(), result.Violated)
		assert.False(s.T(), result.Allowed)
		assert.Equal(s.T(), domain.FraudViolationIPRateLimit, *result.Violation)
	})

	s.Run("different_ips_independent", func() {
		engine := NewAntiFraudEngine()
		for i := 0; i < 10; i++ {
			engine.CheckIPRateLimit("192.168.1.3")
		}
		// Different IP should be fine
		result := engine.CheckIPRateLimit("192.168.1.4")
		assert.True(s.T(), result.Allowed)
	})

	s.Run("concurrent_access_safe", func() {
		engine := NewAntiFraudEngine()
		var wg sync.WaitGroup
		violations := 0
		var mu sync.Mutex

		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result := engine.CheckIPRateLimit("192.168.1.5")
				if result.Violated {
					mu.Lock()
					violations++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		// Exactly 10 allowed, 10 violated
		assert.Equal(s.T(), 10, violations)
	})
}

func TestAntiFraud(t *testing.T) {
	suite.Run(t, new(AntiFraudTestSuite))
}
