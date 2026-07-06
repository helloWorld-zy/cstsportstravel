package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/travel-booking/server/internal/marketing/domain"
)

func TestBanner_TableName(t *testing.T) {
	b := domain.Banner{}
	assert.Equal(t, "banner", b.TableName())
}

func TestBanner_PositionConstants(t *testing.T) {
	assert.Equal(t, "home_top", domain.BannerPositionHomeTop)
	assert.Equal(t, "category", domain.BannerPositionCategory)
	assert.Equal(t, "channel", domain.BannerPositionChannel)
}

func TestBanner_StatusConstants(t *testing.T) {
	assert.Equal(t, "active", domain.BannerStatusActive)
	assert.Equal(t, "inactive", domain.BannerStatusInactive)
}

func TestBanner_ValidatePosition(t *testing.T) {
	tests := []struct {
		position string
		wantErr  bool
	}{
		{"home_top", false},
		{"category", false},
		{"channel", false},
		{"invalid", true},
		{"", true},
	}
	for _, tt := range tests {
		t.Run(tt.position, func(t *testing.T) {
			err := domain.ValidateBannerPosition(tt.position)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBanner_IsActiveAt(t *testing.T) {
	now := time.Now()
	past := now.Add(-24 * time.Hour)
	future := now.Add(24 * time.Hour)

	tests := []struct {
		name     string
		banner   domain.Banner
		checkAt time.Time
		want     bool
	}{
		{
			name:     "active with no time constraints",
			banner:   domain.Banner{Status: domain.BannerStatusActive},
			checkAt: now,
			want:     true,
		},
		{
			name:     "active within time range",
			banner:   domain.Banner{Status: domain.BannerStatusActive, StartTime: &past, EndTime: &future},
			checkAt: now,
			want:     true,
		},
		{
			name:     "active before start time",
			banner:   domain.Banner{Status: domain.BannerStatusActive, StartTime: &future},
			checkAt: now,
			want:     false,
		},
		{
			name:     "active after end time",
			banner:   domain.Banner{Status: domain.BannerStatusActive, EndTime: &past},
			checkAt: now,
			want:     false,
		},
		{
			name:     "inactive banner",
			banner:   domain.Banner{Status: domain.BannerStatusInactive, StartTime: &past, EndTime: &future},
			checkAt: now,
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.banner.IsActiveAt(tt.checkAt)
			assert.Equal(t, tt.want, got)
		})
	}
}
