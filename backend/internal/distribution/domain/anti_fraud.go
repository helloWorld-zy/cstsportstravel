package domain

import "time"

// FraudViolationType represents the type of anti-fraud violation.
type FraudViolationType string

const (
	FraudViolationSelfPurchase  FraudViolationType = "self_purchase"  // 自购
	FraudViolationIdentityFake  FraudViolationType = "identity_fake"  // 身份伪造
	FraudViolationDeviceAbuse   FraudViolationType = "device_abuse"   // 设备滥用
	FraudViolationIPRateLimit   FraudViolationType = "ip_rate_limit"  // IP频率超限
	FraudViolationClickFraud    FraudViolationType = "click_fraud"    // 点击欺诈
	FraudViolationMultiAccount  FraudViolationType = "multi_account"  // 多账号
)

// FraudViolation represents a recorded anti-fraud violation.
type FraudViolation struct {
	ID            uint               `json:"id" gorm:"primaryKey"`
	DistributorID uint               `json:"distributorId" gorm:"index;not null"`
	UserID        uint               `json:"userId" gorm:"index;not null"`
	Type          FraudViolationType `json:"type" gorm:"size:30;not null"`
	Description   string             `json:"description" gorm:"size:500"`
	IPAddress     string             `json:"ipAddress" gorm:"size:45"`
	DeviceID      string             `json:"deviceId" gorm:"size:64"`
	OrderNo       string             `json:"orderNo" gorm:"size:32"`
	CreatedAt     time.Time          `json:"createdAt"`
}

// FraudCheckResult is returned by the anti-fraud engine.
type FraudCheckResult struct {
	Allowed  bool               `json:"allowed"`
	Violated bool               `json:"violated"`
	Violation *FraudViolationType `json:"violation,omitempty"`
	Reason   string             `json:"reason,omitempty"`
}

// DeviceFingerprint tracks device associations for anti-fraud.
type DeviceFingerprint struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	DeviceID    string    `json:"deviceId" gorm:"uniqueIndex;size:64;not null"`
	UserIDs     []uint    `json:"userIds" gorm:"serializer:json"` // Users associated with this device
	IPAddress   string    `json:"ipAddress" gorm:"size:45"`
	LastSeenAt  time.Time `json:"lastSeenAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

// IPPattern tracks IP-based fraud patterns.
type IPPattern struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	IPAddress   string    `json:"ipAddress" gorm:"index;size:45;not null"`
	HitCount    int       `json:"hitCount" gorm:"default:0"`
	WindowStart time.Time `json:"windowStart"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
