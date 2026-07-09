// Package task provides Asynq background task handlers for the Product domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/product/service"
)

// SearchSyncTaskHandler handles Meilisearch sync tasks.
type SearchSyncTaskHandler struct {
	svc    *service.SearchSyncService
	logger *zap.Logger
}

// NewSearchSyncTaskHandler creates a new SearchSyncTaskHandler.
func NewSearchSyncTaskHandler(svc *service.SearchSyncService, logger *zap.Logger) *SearchSyncTaskHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &SearchSyncTaskHandler{svc: svc, logger: logger}
}

// HandleSyncProduct handles meili:sync_product tasks.
func (h *SearchSyncTaskHandler) HandleSyncProduct(ctx context.Context, t *asynq.Task) error {
	var p service.SyncProductIndexPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("unmarshal sync product payload: %w", err)
	}
	if err := h.svc.SyncProduct(p.TenantID, p.ProductID); err != nil {
		h.logger.Error("failed to sync product to meilisearch", zap.Int64("tenant_id", p.TenantID), zap.Int64("product_id", p.ProductID), zap.Error(err))
		return err
	}
	return nil
}

// HandleDeleteProduct handles meili:delete_product tasks.
func (h *SearchSyncTaskHandler) HandleDeleteProduct(ctx context.Context, t *asynq.Task) error {
	var p service.SyncProductIndexPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("unmarshal delete product payload: %w", err)
	}
	if err := h.svc.DeleteProduct(p.TenantID, p.ProductID); err != nil {
		h.logger.Error("failed to delete product from meilisearch", zap.Int64("tenant_id", p.TenantID), zap.Int64("product_id", p.ProductID), zap.Error(err))
		return err
	}
	return nil
}

// HandleSyncSuggestions handles meili:sync_suggestions tasks.
func (h *SearchSyncTaskHandler) HandleSyncSuggestions(ctx context.Context, t *asynq.Task) error {
	// Default to tenant 1 if payload is empty; production enqueue should include tenant_id.
	tenantID := int64(1)
	if len(t.Payload()) > 0 {
		var p service.SyncProductIndexPayload
		if err := json.Unmarshal(t.Payload(), &p); err == nil {
			tenantID = p.TenantID
		}
	}
	if err := h.svc.SyncSuggestions(tenantID); err != nil {
		h.logger.Error("failed to sync suggestions", zap.Error(err))
		return err
	}
	return nil
}
