package model

import (
	"time"
)

// CabinPrice represents per-guest pricing for a cabin category on a specific sailing.
// Each record stores the price for one guest ordinal (1st/2nd/3rd/4th guest).
// All prices are manually set by operations staff — no auto-calculated discounts.
type CabinPrice struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_cabin_price_sailing_cat_guest" json:"tenant_id"`
	SailingID       int64     `gorm:"column:sailing_id;not null;uniqueIndex:uk_cabin_price_sailing_cat_guest" json:"sailing_id"`
	CabinCategoryID int64     `gorm:"column:cabin_category_id;not null;uniqueIndex:uk_cabin_price_sailing_cat_guest" json:"cabin_category_id"`
	GuestOrdinal    int16     `gorm:"column:guest_ordinal;not null;uniqueIndex:uk_cabin_price_sailing_cat_guest" json:"guest_ordinal"`
	PriceCents      int64     `gorm:"column:price_cents;not null" json:"price_cents"`
	TaxCents        int64     `gorm:"column:tax_cents" json:"tax_cents"`
	ServiceFeeCents int64     `gorm:"column:service_fee_cents" json:"service_fee_cents"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	// Association: age-range pricing overrides (optional, for promotions)
	AgeRangePrices []CabinPriceAgeRange `gorm:"foreignKey:CabinPriceID" json:"age_range_prices,omitempty"`
}

// TableName overrides the table name.
func (CabinPrice) TableName() string {
	return "cabin_price"
}

// TotalPerPerson returns the total cost per person (price + tax + service fee).
func (cp *CabinPrice) TotalPerPerson() int64 {
	return cp.PriceCents + cp.TaxCents + cp.ServiceFeeCents
}

// CabinPriceAgeRange represents optional age-based pricing overrides for guest ordinal 2/3/4.
// Used only during cruise line promotions (e.g., "children half price", "infants pay only tax").
// When no age range matches, the default CabinPrice is used as fallback.
type CabinPriceAgeRange struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null;index:idx_cabin_price_age_range" json:"tenant_id"`
	CabinPriceID    int64     `gorm:"column:cabin_price_id;not null;index:idx_cabin_price_age_range" json:"cabin_price_id"`
	AgeMin          int16     `gorm:"column:age_min;not null" json:"age_min"`
	AgeMax          int16     `gorm:"column:age_max;not null" json:"age_max"`
	PriceCents      int64     `gorm:"column:price_cents;not null" json:"price_cents"`
	TaxCents        int64     `gorm:"column:tax_cents" json:"tax_cents"`
	ServiceFeeCents int64     `gorm:"column:service_fee_cents" json:"service_fee_cents"`
	Label           *string   `gorm:"column:label;size:50" json:"label,omitempty"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CabinPriceAgeRange) TableName() string {
	return "cabin_price_age_range"
}

// TotalPerPerson returns the total cost per person for this age range.
func (ar *CabinPriceAgeRange) TotalPerPerson() int64 {
	return ar.PriceCents + ar.TaxCents + ar.ServiceFeeCents
}

// MatchesAge checks if the given age falls within this age range (inclusive).
func (ar *CabinPriceAgeRange) MatchesAge(age int16) bool {
	return age >= ar.AgeMin && age <= ar.AgeMax
}
