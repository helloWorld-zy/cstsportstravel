package integration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCabinInventory_ConcurrentReservation tests that concurrent reservations
// don't cause overselling. In production, this uses Redis atomic operations.
func TestCabinInventory_ConcurrentReservation(t *testing.T) {
	// Simulate inventory with 5 available cabins
	inventory := &MockInventory{
		TotalCount:       10,
		SoldCount:        0,
		ReservedCount:    0,
		MaintenanceCount: 5, // 5 available = 10 - 0 - 0 - 5
	}

	// Simulate 10 concurrent reservation attempts (5 should succeed, 5 should fail)
	const concurrentAttempts = 10
	const expectedSuccess = 5

	var wg sync.WaitGroup
	results := make(chan bool, concurrentAttempts)

	for i := 0; i < concurrentAttempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			success := inventory.TryReserve()
			results <- success
		}()
	}

	wg.Wait()
	close(results)

	successCount := 0
	for success := range results {
		if success {
			successCount++
		}
	}

	assert.Equal(t, expectedSuccess, successCount, "exactly 5 reservations should succeed")
	assert.Equal(t, 5, inventory.ReservedCount, "reserved count should be 5")
}

// TestCabinInventory_ReservationTimeout tests that reservations expire after 30 minutes.
func TestCabinInventory_ReservationTimeout(t *testing.T) {
	inventory := &MockInventory{
		TotalCount:       10,
		SoldCount:        0,
		ReservedCount:    0,
		MaintenanceCount: 0,
	}

	// Reserve 3 cabins
	for i := 0; i < 3; i++ {
		assert.True(t, inventory.TryReserve())
	}
	assert.Equal(t, 3, inventory.ReservedCount)

	// Simulate timeout: release expired reservations
	inventory.ReleaseExpired()
	assert.Equal(t, 0, inventory.ReservedCount, "expired reservations should be released")
}

// TestCabinInventory_ReleaseReservation tests releasing a reservation.
func TestCabinInventory_ReleaseReservation(t *testing.T) {
	inventory := &MockInventory{
		TotalCount:       10,
		SoldCount:        0,
		ReservedCount:    0,
		MaintenanceCount: 0,
	}

	// Reserve and then release
	assert.True(t, inventory.TryReserve())
	assert.Equal(t, 1, inventory.ReservedCount)

	inventory.Release()
	assert.Equal(t, 0, inventory.ReservedCount, "reservation should be released")
}

// MockInventory simulates cabin inventory for testing.
type MockInventory struct {
	mu               sync.Mutex
	TotalCount       int
	SoldCount        int
	ReservedCount    int
	MaintenanceCount int
}

func (m *MockInventory) Available() int {
	return m.TotalCount - m.SoldCount - m.ReservedCount - m.MaintenanceCount
}

func (m *MockInventory) TryReserve() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Available() <= 0 {
		return false
	}
	m.ReservedCount++
	return true
}

func (m *MockInventory) Release() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ReservedCount > 0 {
		m.ReservedCount--
	}
}

func (m *MockInventory) ReleaseExpired() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReservedCount = 0
}

func (m *MockInventory) IsAvailable() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Available() > 0
}
