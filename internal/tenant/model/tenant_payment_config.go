package model

import (
	"time"
)

// TenantPaymentConfig represents payment channel configuration for a tenant.
// API keys are encrypted using AES-256-GCM before storage.
type TenantPaymentConfig struct {
	ID               int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID         int64      `gorm:"column:tenant_id;not null;uniqueIndex:uk_tenant_payment_channel" json:"tenant_id"`
	Channel          string     `gorm:"column:channel;size:20;not null;uniqueIndex:uk_tenant_payment_channel" json:"channel"`
	IsEnabled        bool       `gorm:"column:is_enabled;not null;default:false" json:"is_enabled"`
	MerchantID       *string    `gorm:"column:merchant_id;size:100" json:"merchant_id,omitempty"`
	APIKeyEncrypted  *string    `gorm:"column:api_key_encrypted;type:text" json:"-"`
	AppID            *string    `gorm:"column:app_id;size:100" json:"app_id,omitempty"`
	CertificateURL   *string    `gorm:"column:certificate_url;size:500" json:"certificate_url,omitempty"`
	SettlementAccount *string   `gorm:"column:settlement_account;size:100" json:"settlement_account,omitempty"`
	ReviewStatus     string     `gorm:"column:review_status;size:20;not null;default:pending" json:"review_status"`
	ReviewedBy       *int64     `gorm:"column:reviewed_by" json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time `gorm:"column:reviewed_at" json:"reviewed_at,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (TenantPaymentConfig) TableName() string {
	return "tenant_payment_config"
}

// Payment channel constants.
const (
	PaymentChannelAlipay    = "alipay"
	PaymentChannelWechat    = "wechat"
	PaymentChannelUnionPay  = "unionpay"
)

// Review status constants.
const (
	ReviewStatusPending  = "pending"
	ReviewStatusApproved = "approved"
	ReviewStatusRejected = "rejected"
)

// AllPaymentChannels returns all supported payment channels.
func AllPaymentChannels() []string {
	return []string{
		PaymentChannelAlipay,
		PaymentChannelWechat,
		PaymentChannelUnionPay,
	}
}
