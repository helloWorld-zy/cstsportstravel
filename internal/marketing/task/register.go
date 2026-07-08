// Package task handles Asynq scheduled tasks for the analytics module.
package task

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/service"
)

// RegisterAsynqHandlers registers all marketing analytics and campaign task
// handlers on the given Asynq serve mux.
func RegisterAsynqHandlers(mux *asynq.ServeMux, db *gorm.DB, rdb *redis.Client, campaignSvc *service.CampaignPageService, logger *zap.Logger) {
	daily := NewDailyAggregationTask(db, logger)
	mux.HandleFunc(TaskTypeDailySalesAggregation, daily.ProcessTask)

	rfm := NewRFMCalculationTask(db, logger)
	mux.HandleFunc(TaskTypeRFMCalculation, rfm.ProcessTask)

	campaign := NewCampaignTaskHandler(campaignSvc, logger)
	RegisterCampaignTasks(mux, campaign)

	exportSvc := service.NewReportExportService(db, rdb, nil, logger)
	export := NewReportExportTaskHandler(exportSvc, logger)
	RegisterReportExportTasks(mux, export)
}

// RegisterSchedules registers all marketing periodic tasks on the given scheduler.
// Schedules run against tenant 0 as a default entry point; production deployments
// may enqueue per-tenant tasks or use a tenant-list wrapper.
func RegisterSchedules(scheduler *asynq.Scheduler) error {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	dailyPayload := DailyAggregationPayload{TenantID: 0, Date: yesterday}
	dailyData, err := json.Marshal(dailyPayload)
	if err != nil {
		return fmt.Errorf("marshal daily aggregation payload: %w", err)
	}
	if _, err := scheduler.Register("0 0 * * *", asynq.NewTask(TaskTypeDailySalesAggregation, dailyData)); err != nil {
		return fmt.Errorf("register daily sales aggregation schedule: %w", err)
	}

	rfmPayload := RFMCalculationPayload{TenantID: 0, Date: yesterday}
	rfmData, err := json.Marshal(rfmPayload)
	if err != nil {
		return fmt.Errorf("marshal rfm payload: %w", err)
	}
	if _, err := scheduler.Register("0 1 * * *", asynq.NewTask(TaskTypeRFMCalculation, rfmData)); err != nil {
		return fmt.Errorf("register rfm calculation schedule: %w", err)
	}

	return nil
}
