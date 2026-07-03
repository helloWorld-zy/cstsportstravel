// Package domain defines the core domain models for the distribution system.
package domain

import "time"

// CommissionStatus represents the lifecycle status of a commission detail.
type CommissionStatus string

const (
	CommissionStatusPending      CommissionStatus = "pending"      // 待结算
	CommissionStatusFrozen       CommissionStatus = "frozen"       // 冻结中
	CommissionStatusWithdrawable CommissionStatus = "withdrawable" // 可提现
	CommissionStatusWithdrawn    CommissionStatus = "withdrawn"    // 已提现
	CommissionStatusRecovered    CommissionStatus = "recovered"    // 已追回
)

// CommissionDetail represents a commission record for a distribution order.
type CommissionDetail struct {
	ID              uint             `json:"id" gorm:"primaryKey"`
	DistributorID   uint             `json:"distributorId" gorm:"index;not null"`
	OrderID         uint             `json:"orderId" gorm:"index;not null"`
	OrderNo         string           `json:"orderNo" gorm:"size:32;not null"`
	ParentID        *uint            `json:"parentId"` // L1 distributor (nil if direct)
	Level           int              `json:"level" gorm:"not null"` // 1 or 2
	BaseAmount      int64            `json:"baseAmount" gorm:"not null"` // Commission base in cents
	Rate            float64          `json:"rate" gorm:"not null"` // Commission rate (0.0-1.0)
	Amount          int64            `json:"amount" gorm:"not null"` // Calculated commission in cents
	Status          CommissionStatus `json:"status" gorm:"size:20;not null;default:'pending'"`
	FreezeUntil     *time.Time       `json:"freezeUntil"`
	ProductID       uint             `json:"productId" gorm:"index"`
	ProductCategory string           `json:"productCategory" gorm:"size:50"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

// CommissionRule defines the commission rate configuration.
type CommissionRule struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Scope       string    `json:"scope" gorm:"size:20;not null"` // global, category, product
	ScopeValue  string    `json:"scopeValue" gorm:"size:100"`    // category name or product ID
	Level1Rate  float64   `json:"level1Rate" gorm:"not null"`    // Direct referral rate
	Level2Rate  float64   `json:"level2Rate" gorm:"not null"`    // Indirect referral rate
	MinAmount   int64     `json:"minAmount"`                     // Minimum order amount to qualify
	MaxRate     float64   `json:"maxRate"`                       // Maximum total rate cap
	Priority    int       `json:"priority" gorm:"default:0"`     // Higher = higher priority
	Enabled     bool      `json:"enabled" gorm:"default:true"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Distributor represents a distribution partner.
type Distributor struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"userId" gorm:"uniqueIndex;not null"`
	DistributorCode string    `json:"distributorCode" gorm:"uniqueIndex;size:8;not null"`
	Type            string    `json:"type" gorm:"size:20;not null"` // personal, enterprise
	Status          string    `json:"status" gorm:"size:20;not null;default:'pending'"`
	Grade           string    `json:"grade" gorm:"size:20;not null;default:'normal'"` // normal, senior
	ParentID        *uint     `json:"parentId" gorm:"index"`
	RealName        string    `json:"realName" gorm:"size:50"`
	Phone           string    `json:"phone" gorm:"size:20"`
	TotalCommission int64     `json:"totalCommission" gorm:"default:0"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
