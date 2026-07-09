// Package task provides Asynq background task handlers for the Product domain.
package task

import (
	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/product/service"
)

// RegisterAsynqHandlers registers all product search-sync task handlers on the given mux.
func RegisterAsynqHandlers(mux *asynq.ServeMux, syncSvc *service.SearchSyncService, logger *zap.Logger) {
	if mux == nil || syncSvc == nil {
		return
	}
	h := NewSearchSyncTaskHandler(syncSvc, logger)
	mux.HandleFunc(service.TaskTypeSyncProduct, h.HandleSyncProduct)
	mux.HandleFunc(service.TaskTypeDeleteProduct, h.HandleDeleteProduct)
	mux.HandleFunc(service.TaskTypeSyncSuggestions, h.HandleSyncSuggestions)
}
