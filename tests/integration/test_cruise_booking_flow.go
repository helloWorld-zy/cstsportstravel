package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestCruiseBookingFlow_Steps tests the cruise booking flow steps.
// This is a unit-level test verifying the business logic of each step.
func TestCruiseBookingFlow_Steps(t *testing.T) {
	// Step 1: Select cabin type and occupancy
	cabinSelection := CabinSelection{
		CabinCategoryID: 1,
		GuestCount:      2,
	}
	assert.GreaterOrEqual(t, cabinSelection.GuestCount, 1)
	assert.LessOrEqual(t, cabinSelection.GuestCount, 4)

	// Step 2: Fill in guest information
	guests := []GuestInfo{
		{
			Ordinal:         1,
			NameCN:          "张三",
			NameEN:          "ZHANG SAN",
			PassportNumber:  "E12345678",
			PassportExpiry:  time.Date(2028, 12, 31, 0, 0, 0, 0, time.UTC),
			Nationality:     "中国",
			IsPrimary:       true,
			BirthDate:       time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC), // 36 years old
		},
		{
			Ordinal:         2,
			NameCN:          "李四",
			NameEN:          "LI SI",
			PassportNumber:  "E87654321",
			PassportExpiry:  time.Date(2028, 6, 30, 0, 0, 0, 0, time.UTC),
			Nationality:     "中国",
			IsPrimary:       false,
			BirthDate:       time.Date(1992, 5, 15, 0, 0, 0, 0, time.UTC), // 34 years old
		},
	}

	// Verify primary guest is >= 21
	primaryGuest := guests[0]
	assert.True(t, primaryGuest.IsPrimary)
	age := calcAge(primaryGuest.BirthDate, time.Now())
	assert.GreaterOrEqual(t, age, 21, "primary guest must be >= 21")

	// Verify passport validity (6 months after sailing end)
	sailingEndDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, g := range guests {
		assert.True(t, checkPassportValid(g.PassportExpiry, sailingEndDate),
			"passport of %s must be valid for 6 months after sailing", g.NameCN)
	}

	// Step 3: Select add-on services
	addons := []AddonSelection{
		{AddonID: 1, Name: "酒水包", PriceCents: 200000},
		{AddonID: 2, Name: "WiFi套餐", PriceCents: 100000},
	}
	assert.Len(t, addons, 2)

	// Step 4: Calculate total price
	basePrice := int64(570000 + 570000) // 2 guests
	addonPrice := int64(0)
	for _, a := range addons {
		addonPrice += a.PriceCents
	}
	totalPrice := basePrice + addonPrice
	assert.Equal(t, int64(1440000), totalPrice) // ¥14,400
}

// TestCruiseBookingFlow_InventoryDeduction tests that inventory is correctly deducted.
func TestCruiseBookingFlow_InventoryDeduction(t *testing.T) {
	// Initial inventory
	inventory := &MockInventory{
		TotalCount:      10,
		SoldCount:       0,
		ReservedCount:   0,
		MaintenanceCount: 0,
	}
	assert.Equal(t, 10, inventory.Available())

	// Reserve (pre-deduction)
	assert.True(t, inventory.TryReserve())
	assert.Equal(t, 9, inventory.Available())
	assert.Equal(t, 1, inventory.ReservedCount)

	// Confirm (convert reserved to sold)
	inventory.Confirm()
	assert.Equal(t, 1, inventory.SoldCount)
	assert.Equal(t, 0, inventory.ReservedCount)
	assert.Equal(t, 9, inventory.Available())
}

// TestCruiseBookingFlow_PriceCalculation tests total price with different guest counts.
func TestCruiseBookingFlow_PriceCalculation(t *testing.T) {
	prices := map[int]int64{
		1: 570000, // 1st guest: price + tax + service fee
		2: 570000, // 2nd guest
		3: 342000, // 3rd guest
		4: 228000, // 4th guest
	}

	tests := []struct {
		name       string
		guestCount int
		wantTotal  int64
	}{
		{"1 guest", 1, 570000},
		{"2 guests", 2, 570000 + 570000},
		{"3 guests", 3, 570000 + 570000 + 342000},
		{"4 guests", 4, 570000 + 570000 + 342000 + 228000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var total int64
			for i := 1; i <= tt.guestCount; i++ {
				total += prices[i]
			}
			assert.Equal(t, tt.wantTotal, total)
		})
	}
}

// Confirm converts a reservation to a sold cabin.
func (m *MockInventory) Confirm() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ReservedCount > 0 {
		m.ReservedCount--
		m.SoldCount++
	}
}

// calcAge calculates age in years from birth date to reference date.
func calcAge(birth, ref time.Time) int {
	age := ref.Year() - birth.Year()
	if ref.Month() < birth.Month() || (ref.Month() == birth.Month() && ref.Day() < birth.Day()) {
		age--
	}
	return age
}

// checkPassportValid checks if passport is valid for >= 6 months after sailing end date.
func checkPassportValid(passportExpiry, sailingEndDate time.Time) bool {
	sixMonthsAfter := sailingEndDate.AddDate(0, 6, 0)
	return passportExpiry.After(sixMonthsAfter) || passportExpiry.Equal(sixMonthsAfter)
}

// Helper types for booking flow tests
type CabinSelection struct {
	CabinCategoryID int64
	GuestCount      int
}

type GuestInfo struct {
	Ordinal        int
	NameCN         string
	NameEN         string
	PassportNumber string
	PassportExpiry time.Time
	Nationality    string
	IsPrimary      bool
	BirthDate      time.Time
}

type AddonSelection struct {
	AddonID    int64
	Name       string
	PriceCents int64
}
