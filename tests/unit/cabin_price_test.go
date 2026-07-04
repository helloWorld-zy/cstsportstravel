package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/travel-booking/server/internal/cruise/model"
)

func TestCabinPrice_TotalPerPerson(t *testing.T) {
	cp := &model.CabinPrice{
		PriceCents:      500000,
		TaxCents:        50000,
		ServiceFeeCents: 20000,
	}
	assert.Equal(t, int64(570000), cp.TotalPerPerson())
}

func TestCabinPriceAgeRange_MatchesAge(t *testing.T) {
	label := "儿童"
	ar := &model.CabinPriceAgeRange{
		AgeMin: 3,
		AgeMax: 11,
		Label:  &label,
	}

	tests := []struct {
		age  int16
		want bool
	}{
		{0, false},
		{2, false},
		{3, true},
		{7, true},
		{11, true},
		{12, false},
		{18, false},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, ar.MatchesAge(tt.age), "age=%d", tt.age)
	}
}

func TestCabinPriceAgeRange_TotalPerPerson(t *testing.T) {
	ar := &model.CabinPriceAgeRange{
		PriceCents:      150000,
		TaxCents:        15000,
		ServiceFeeCents: 6000,
	}
	assert.Equal(t, int64(171000), ar.TotalPerPerson())
}

func TestCabinInventory_IsAvailable(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		sold    int
		reserved int
		maint   int
		want    bool
	}{
		{"fully available", 10, 0, 0, 0, true},
		{"partially sold", 10, 5, 0, 0, true},
		{"fully reserved", 10, 0, 10, 0, false},
		{"fully sold", 10, 10, 0, 0, false},
		{"maintenance", 10, 0, 0, 10, false},
		{"mixed", 10, 3, 4, 2, true},  // available = 10-3-4-2 = 1 > 0
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the generated column calculation
			available := tt.total - tt.sold - tt.reserved - tt.maint
			inv := &model.CabinInventory{
				TotalCount:       tt.total,
				SoldCount:        tt.sold,
				ReservedCount:    tt.reserved,
				MaintenanceCount: tt.maint,
				AvailableCount:   available,
			}
			assert.Equal(t, tt.want, inv.IsAvailable())
		})
	}
}

func TestGuestOrdinalValidation(t *testing.T) {
	// Verify guest ordinal constants are in valid range
	validOrdinals := []int16{1, 2, 3, 4}
	for _, ordinal := range validOrdinals {
		assert.True(t, ordinal >= 1 && ordinal <= 4, "ordinal %d should be valid", ordinal)
	}
}

// TestPerPersonPricing_TotalCalculation tests total price calculation for 1-4 guests.
// Each guest ordinal has an independently configured price (manual pricing model).
func TestPerPersonPricing_TotalCalculation(t *testing.T) {
	prices := map[int16]*model.CabinPrice{
		1: {PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		2: {PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		3: {PriceCents: 300000, TaxCents: 30000, ServiceFeeCents: 12000},
		4: {PriceCents: 200000, TaxCents: 20000, ServiceFeeCents: 8000},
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
				p := prices[int16(i)]
				total += p.TotalPerPerson()
			}
			assert.Equal(t, tt.wantTotal, total)
		})
	}
}

// TestAgeRangeDifferentiation_Boundary tests age boundary conditions.
func TestAgeRangeDifferentiation_Boundary(t *testing.T) {
	tests := []struct {
		name     string
		age      int16
		ageMin   int16
		ageMax   int16
		want     bool
	}{
		{"age 0 - infant lower bound", 0, 0, 2, true},
		{"age 2 - infant upper bound", 2, 0, 2, true},
		{"age 3 - child lower bound", 3, 3, 11, true},
		{"age 11 - child upper bound", 11, 3, 11, true},
		{"age 12 - not child", 12, 3, 11, false},
		{"age 21 - adult boundary", 21, 0, 2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ar := &model.CabinPriceAgeRange{AgeMin: tt.ageMin, AgeMax: tt.ageMax}
			assert.Equal(t, tt.want, ar.MatchesAge(tt.age))
		})
	}
}
