package task

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/service"
)

func TestCampaignTaskHandler_PublishAndOffline(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&domain.CampaignPage{})
	require.NoError(t, err)

	campaignSvc := service.NewCampaignPageService(db, nil, zaptest.NewLogger(t), "")
	handler := NewCampaignTaskHandler(campaignSvc, zaptest.NewLogger(t))

	page := &domain.CampaignPage{
		TenantID: 1,
		Name:     "Summer Sale",
		Slug:     "summer-sale",
		Status:   domain.CampaignPageStatusDraft,
		Components: domain.ComponentConfigArray{
			{Type: domain.ComponentTypeBanner, Order: 1, Props: map[string]interface{}{"title": "sale"}},
		},
		CreatedBy: 1,
	}
	require.NoError(t, db.Create(page).Error)

	payload, err := json.Marshal(CampaignTaskPayload{CampaignPageID: page.ID, TenantID: page.TenantID})
	require.NoError(t, err)

	err = handler.HandlePublishTask(context.Background(), asynq.NewTask("campaign:publish", payload))
	require.NoError(t, err)

	var published domain.CampaignPage
	require.NoError(t, db.First(&published, page.ID).Error)
	require.Equal(t, domain.CampaignPageStatusPublished, published.Status)

	err = handler.HandleOfflineTask(context.Background(), asynq.NewTask("campaign:offline", payload))
	require.NoError(t, err)

	var offline domain.CampaignPage
	require.NoError(t, db.First(&offline, page.ID).Error)
	require.Equal(t, domain.CampaignPageStatusOffline, offline.Status)
	require.WithinDuration(t, time.Now(), offline.UpdatedAt, 2*time.Second)
}
