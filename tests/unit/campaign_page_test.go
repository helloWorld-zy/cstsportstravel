package unit

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/marketing/domain"
)

func TestCampaignPage_TableName(t *testing.T) {
	cp := domain.CampaignPage{}
	assert.Equal(t, "campaign_page", cp.TableName())
}

func TestCampaignPage_StatusConstants(t *testing.T) {
	assert.Equal(t, "draft", domain.CampaignPageStatusDraft)
	assert.Equal(t, "published", domain.CampaignPageStatusPublished)
	assert.Equal(t, "offline", domain.CampaignPageStatusOffline)
}

func TestCampaignPage_ComponentTypes(t *testing.T) {
	assert.Equal(t, "banner", domain.ComponentTypeBanner)
	assert.Equal(t, "coupon_claim", domain.ComponentTypeCouponClaim)
	assert.Equal(t, "product_list", domain.ComponentTypeProductList)
	assert.Equal(t, "countdown", domain.ComponentTypeCountdown)
	assert.Equal(t, "rules", domain.ComponentTypeRules)
	assert.Equal(t, "share", domain.ComponentTypeShare)
}

func TestCampaignPage_ValidateComponentType(t *testing.T) {
	tests := []struct {
		compType string
		wantErr  bool
	}{
		{"banner", false},
		{"coupon_claim", false},
		{"product_list", false},
		{"countdown", false},
		{"rules", false},
		{"share", false},
		{"invalid_type", true},
		{"", true},
	}
	for _, tt := range tests {
		t.Run(tt.compType, func(t *testing.T) {
			err := domain.ValidateComponentType(tt.compType)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCampaignPage_ComponentsJSON(t *testing.T) {
	components := []domain.ComponentConfig{
		{
			Type:  domain.ComponentTypeBanner,
			Order: 1,
			Props: map[string]interface{}{
				"image_url": "https://example.com/banner.jpg",
				"title":     "暑期邮轮嘉年华",
				"subtitle":  "精选航线 限时特惠",
			},
		},
		{
			Type:  domain.ComponentTypeCouponClaim,
			Order: 2,
			Props: map[string]interface{}{
				"coupon_ids": []interface{}{float64(1), float64(2), float64(3)},
				"layout":     "horizontal",
			},
		},
		{
			Type:  domain.ComponentTypeProductList,
			Order: 3,
			Props: map[string]interface{}{
				"source":      "manual",
				"product_ids": []interface{}{float64(10), float64(20), float64(30)},
				"columns":     float64(2),
				"show_price":  true,
			},
		},
		{
			Type:  domain.ComponentTypeCountdown,
			Order: 4,
			Props: map[string]interface{}{
				"end_time": "2026-08-31T23:59:59+08:00",
				"title":    "限时抢购倒计时",
			},
		},
		{
			Type:  domain.ComponentTypeRules,
			Order: 5,
			Props: map[string]interface{}{
				"content": "活动规则说明...",
			},
		},
		{
			Type:  domain.ComponentTypeShare,
			Order: 6,
			Props: map[string]interface{}{
				"title":     "分享给好友",
				"image_url": "https://example.com/share.jpg",
			},
		},
	}

	// Test JSON serialization roundtrip
	data, err := json.Marshal(components)
	require.NoError(t, err)

	var decoded []domain.ComponentConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Len(t, decoded, 6)
	assert.Equal(t, domain.ComponentTypeBanner, decoded[0].Type)
	assert.Equal(t, 1, decoded[0].Order)
	assert.Equal(t, "暑期邮轮嘉年华", decoded[0].Props["title"])
}

func TestCampaignPage_IsPublishable(t *testing.T) {
	tests := []struct {
		name string
		cp   domain.CampaignPage
		want bool
	}{
		{
			name: "draft with components is publishable",
			cp: domain.CampaignPage{
				Status: domain.CampaignPageStatusDraft,
				Components: []domain.ComponentConfig{
					{Type: domain.ComponentTypeBanner, Order: 1, Props: map[string]interface{}{"title": "test"}},
				},
			},
			want: true,
		},
		{
			name: "draft without components is not publishable",
			cp: domain.CampaignPage{
				Status:     domain.CampaignPageStatusDraft,
				Components: []domain.ComponentConfig{},
			},
			want: false,
		},
		{
			name: "published is not publishable",
			cp: domain.CampaignPage{
				Status: domain.CampaignPageStatusPublished,
				Components: []domain.ComponentConfig{
					{Type: domain.ComponentTypeBanner, Order: 1, Props: map[string]interface{}{}},
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.cp.IsPublishable()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCampaignPage_IsOnline(t *testing.T) {
	now := time.Now()
	past := now.Add(-1 * time.Hour)
	future := now.Add(1 * time.Hour)

	tests := []struct {
		name string
		cp   domain.CampaignPage
		want bool
	}{
		{
			name: "published with no offline time",
			cp:   domain.CampaignPage{Status: domain.CampaignPageStatusPublished},
			want: true,
		},
		{
			name: "published with future offline time",
			cp:   domain.CampaignPage{Status: domain.CampaignPageStatusPublished, OfflineAt: &future},
			want: true,
		},
		{
			name: "published with past offline time",
			cp:   domain.CampaignPage{Status: domain.CampaignPageStatusPublished, OfflineAt: &past},
			want: false,
		},
		{
			name: "draft page",
			cp:   domain.CampaignPage{Status: domain.CampaignPageStatusDraft},
			want: false,
		},
		{
			name: "offline page",
			cp:   domain.CampaignPage{Status: domain.CampaignPageStatusOffline},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.cp.IsOnline()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestComponentConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		comp    domain.ComponentConfig
		wantErr bool
	}{
		{
			name:    "valid banner component",
			comp:    domain.ComponentConfig{Type: domain.ComponentTypeBanner, Order: 1, Props: map[string]interface{}{"title": "test"}},
			wantErr: false,
		},
		{
			name:    "invalid component type",
			comp:    domain.ComponentConfig{Type: "unknown", Order: 1, Props: map[string]interface{}{}},
			wantErr: true,
		},
		{
			name:    "missing props",
			comp:    domain.ComponentConfig{Type: domain.ComponentTypeBanner, Order: 1},
			wantErr: true,
		},
		{
			name:    "zero order",
			comp:    domain.ComponentConfig{Type: domain.ComponentTypeBanner, Order: 0, Props: map[string]interface{}{}},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.comp.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
