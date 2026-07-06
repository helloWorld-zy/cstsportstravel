// Package task provides Asynq task handlers for the Marketing domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/service"
)

// CampaignTaskPayload holds the payload for campaign publish/offline tasks.
type CampaignTaskPayload struct {
	CampaignPageID int64 `json:"campaign_page_id"`
	TenantID       int64 `json:"tenant_id"`
}

// CampaignTaskHandler handles Asynq tasks for campaign page publish/offline.
type CampaignTaskHandler struct {
	campaignService *service.CampaignPageService
	logger          *zap.Logger
}

// NewCampaignTaskHandler creates a new CampaignTaskHandler.
func NewCampaignTaskHandler(campaignService *service.CampaignPageService, logger *zap.Logger) *CampaignTaskHandler {
	return &CampaignTaskHandler{
		campaignService: campaignService,
		logger:          logger,
	}
}

// HandlePublishTask handles the campaign:publish Asynq task.
// This is called when a scheduled publish time arrives.
func (h *CampaignTaskHandler) HandlePublishTask(ctx context.Context, t *asynq.Task) error {
	var payload CampaignTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.logger.Error("failed to unmarshal publish task payload", zap.Error(err))
		return fmt.Errorf("failed to unmarshal publish task payload: %w", err)
	}

	h.logger.Info("processing campaign publish task",
		zap.Int64("page_id", payload.CampaignPageID),
		zap.Int64("tenant_id", payload.TenantID),
	)

	if err := h.campaignService.PublishByTask(ctx, payload.CampaignPageID, payload.TenantID); err != nil {
		h.logger.Error("failed to publish campaign page via task",
			zap.Int64("page_id", payload.CampaignPageID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to publish campaign page: %w", err)
	}

	h.logger.Info("campaign page published via task",
		zap.Int64("page_id", payload.CampaignPageID),
	)
	return nil
}

// HandleOfflineTask handles the campaign:offline Asynq task.
// This is called when a scheduled offline time arrives.
func (h *CampaignTaskHandler) HandleOfflineTask(ctx context.Context, t *asynq.Task) error {
	var payload CampaignTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.logger.Error("failed to unmarshal offline task payload", zap.Error(err))
		return fmt.Errorf("failed to unmarshal offline task payload: %w", err)
	}

	h.logger.Info("processing campaign offline task",
		zap.Int64("page_id", payload.CampaignPageID),
		zap.Int64("tenant_id", payload.TenantID),
	)

	if err := h.campaignService.OfflineByTask(ctx, payload.CampaignPageID, payload.TenantID); err != nil {
		h.logger.Error("failed to offline campaign page via task",
			zap.Int64("page_id", payload.CampaignPageID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to offline campaign page: %w", err)
	}

	h.logger.Info("campaign page offlined via task",
		zap.Int64("page_id", payload.CampaignPageID),
	)
	return nil
}

// RegisterCampaignTasks registers campaign-related Asynq task handlers.
func RegisterCampaignTasks(mux *asynq.ServeMux, handler *CampaignTaskHandler) {
	mux.HandleFunc("campaign:publish", handler.HandlePublishTask)
	mux.HandleFunc("campaign:offline", handler.HandleOfflineTask)
}
