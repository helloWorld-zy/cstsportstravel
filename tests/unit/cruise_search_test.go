package unit

import (
	"testing"
	"time"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/service"
)

// --- Price Calculation Tests (T049) ---

func TestCalculatePrice_BasicTwoGuests(t *testing.T) {
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
	}

	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests: []service.GuestInfoRequest{
			{Ordinal: 1},
			{Ordinal: 2},
		},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if len(result.Guests) != 2 {
		t.Fatalf("expected 2 guests, got %d", len(result.Guests))
	}
	if result.Guests[0].PriceCents != 500000 {
		t.Errorf("guest 1 price: expected 500000, got %d", result.Guests[0].PriceCents)
	}
	if result.TotalCents != 1140000 {
		t.Errorf("total: expected 1140000, got %d", result.TotalCents)
	}
	if result.TotalDisplay != "¥11400.00" {
		t.Errorf("total display: expected ¥11400.00, got %s", result.TotalDisplay)
	}
}

func TestCalculatePrice_FourGuests_DifferentOrdinals(t *testing.T) {
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{GuestOrdinal: 3, PriceCents: 300000, TaxCents: 30000, ServiceFeeCents: 12000},
		{GuestOrdinal: 4, PriceCents: 300000, TaxCents: 30000, ServiceFeeCents: 12000},
	}

	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests: []service.GuestInfoRequest{
			{Ordinal: 1}, {Ordinal: 2}, {Ordinal: 3}, {Ordinal: 4},
		},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if result.TotalCents != 1824000 {
		t.Errorf("total: expected 1824000, got %d", result.TotalCents)
	}
}

func TestCalculatePrice_SingleGuest(t *testing.T) {
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
	}

	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests:          []service.GuestInfoRequest{{Ordinal: 1}},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.TotalCents != 570000 {
		t.Errorf("total: expected 570000, got %d", result.TotalCents)
	}
}

func TestCalculatePrice_WithAgeRangeOverride(t *testing.T) {
	childLabel := "儿童"
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{
			GuestOrdinal: 3, PriceCents: 300000, TaxCents: 30000, ServiceFeeCents: 12000,
			AgeRangePrices: []model.CabinPriceAgeRange{
				{AgeMin: 0, AgeMax: 2, PriceCents: 50000, TaxCents: 50000, ServiceFeeCents: 0},
				{AgeMin: 3, AgeMax: 11, PriceCents: 150000, TaxCents: 15000, ServiceFeeCents: 6000, Label: &childLabel},
			},
		},
	}

	age8 := int16(8)
	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests: []service.GuestInfoRequest{
			{Ordinal: 1}, {Ordinal: 2}, {Ordinal: 3, Age: &age8},
		},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if result.Guests[2].PriceCents != 150000 {
		t.Errorf("guest 3 price: expected 150000, got %d", result.Guests[2].PriceCents)
	}
	if result.Guests[2].AgeRangeLabel == nil || *result.Guests[2].AgeRangeLabel != "儿童" {
		t.Errorf("guest 3 age range label: expected 儿童")
	}
	if result.TotalCents != 1311000 {
		t.Errorf("total: expected 1311000, got %d", result.TotalCents)
	}
}

func TestCalculatePrice_AgeNotInRange_Fallback(t *testing.T) {
	childLabel := "儿童"
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{
			GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000,
			AgeRangePrices: []model.CabinPriceAgeRange{
				{AgeMin: 3, AgeMax: 11, PriceCents: 250000, TaxCents: 25000, ServiceFeeCents: 10000, Label: &childLabel},
			},
		},
	}

	age35 := int16(35)
	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests:          []service.GuestInfoRequest{{Ordinal: 1}, {Ordinal: 2, Age: &age35}},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	// Age 35 doesn't match 3-11, fallback to default
	if result.Guests[1].PriceCents != 500000 {
		t.Errorf("guest 2 price: expected 500000 (fallback), got %d", result.Guests[1].PriceCents)
	}
	if result.Guests[1].AgeRangeLabel != nil {
		t.Errorf("guest 2 age range label: expected nil")
	}
}

func TestCalculatePrice_InfantAgeRange(t *testing.T) {
	infantLabel := "婴儿"
	prices := []model.CabinPrice{
		{GuestOrdinal: 1, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000},
		{
			GuestOrdinal: 2, PriceCents: 500000, TaxCents: 50000, ServiceFeeCents: 20000,
			AgeRangePrices: []model.CabinPriceAgeRange{
				{AgeMin: 0, AgeMax: 2, PriceCents: 50000, TaxCents: 50000, ServiceFeeCents: 0, Label: &infantLabel},
			},
		},
	}

	age1 := int16(1)
	req := service.CalculatePriceRequest{
		CabinCategoryID: 1,
		Guests:          []service.GuestInfoRequest{{Ordinal: 1}, {Ordinal: 2, Age: &age1}},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if result.Guests[1].PriceCents != 50000 {
		t.Errorf("guest 2 price: expected 50000 (infant), got %d", result.Guests[1].PriceCents)
	}
	if result.TotalCents != 670000 {
		t.Errorf("total: expected 670000, got %d", result.TotalCents)
	}
}

func TestCalculatePrice_NoPrices(t *testing.T) {
	prices := []model.CabinPrice{}
	req := service.CalculatePriceRequest{
		CabinCategoryID: 999,
		Guests:          []service.GuestInfoRequest{{Ordinal: 1}},
	}

	result := service.CalculatePriceFromData(prices, req)
	if result != nil {
		t.Errorf("expected nil result for no prices, got %+v", result)
	}
}

// --- Search Filter Tests (T045) ---

func TestSearchFilter_SetDefaults(t *testing.T) {
	f := service.SearchFilter{}
	f.SetDefaults()

	if f.Page != 1 {
		t.Errorf("default page: expected 1, got %d", f.Page)
	}
	if f.PageSize != 20 {
		t.Errorf("default page_size: expected 20, got %d", f.PageSize)
	}
}

func TestSearchFilter_PageBounds(t *testing.T) {
	f := service.SearchFilter{Page: 0, PageSize: 200}
	f.SetDefaults()

	if f.Page != 1 {
		t.Errorf("page 0 → expected 1, got %d", f.Page)
	}
	// PageSize > 100 resets to default 20
	if f.PageSize != 20 {
		t.Errorf("page_size 200 → expected 20 (default), got %d", f.PageSize)
	}
}

// --- Guest Validation Tests (T051) ---

func TestValidatePrimaryBooker_Age21(t *testing.T) {
	birthDate := time.Date(2005, 7, 4, 0, 0, 0, 0, time.UTC)
	bookingDate := time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC)

	err := service.ValidatePrimaryBookerAge(birthDate, bookingDate)
	if err != nil {
		t.Errorf("age exactly 21 should pass, got: %v", err)
	}
}

func TestValidatePrimaryBooker_Age20_Fails(t *testing.T) {
	birthDate := time.Date(2006, 7, 4, 0, 0, 0, 0, time.UTC)
	bookingDate := time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC)

	err := service.ValidatePrimaryBookerAge(birthDate, bookingDate)
	if err == nil {
		t.Error("age 20 should fail validation")
	}
}

func TestValidatePassport_ExactlySixMonths(t *testing.T) {
	returnDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	passportExpiry := time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)

	err := service.ValidatePassportExpiry(passportExpiry, returnDate)
	if err != nil {
		t.Errorf("exactly 6 months should pass, got: %v", err)
	}
}

func TestValidatePassport_LessThanSixMonths(t *testing.T) {
	returnDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	passportExpiry := time.Date(2027, 5, 31, 0, 0, 0, 0, time.UTC)

	err := service.ValidatePassportExpiry(passportExpiry, returnDate)
	if err == nil {
		t.Error("less than 6 months should fail")
	}
}

func TestValidateEmergencyContact_NotInGuestList(t *testing.T) {
	guests := []service.GuestBookingInfo{
		{NameCN: "张三", Phone: "13800138000", PassportNumber: "E12345678"},
		{NameCN: "李四", Phone: "13800138001", PassportNumber: "E87654321"},
	}

	err := service.ValidateEmergencyContact("张三", "13900139000", guests)
	if err == nil {
		t.Error("emergency contact being a guest by name should fail")
	}

	err = service.ValidateEmergencyContact("王五", "13800138000", guests)
	if err == nil {
		t.Error("emergency contact being a guest by phone should fail")
	}

	err = service.ValidateEmergencyContact("王五", "13900139000", guests)
	if err != nil {
		t.Errorf("non-guest emergency contact should pass, got: %v", err)
	}
}
