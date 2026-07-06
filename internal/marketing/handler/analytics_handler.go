// Package handler provides HTTP handlers for the marketing domain.
package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/marketing/service"
)

// AnalyticsHandler handles analytics-related HTTP requests.
type AnalyticsHandler struct {
	salesSvc    *service.SalesDashboardService
	funnelSvc   *service.FunnelService
	userSvc     *service.UserAnalyticsService
	financeSvc  *service.FinanceReportService
	exportSvc   *service.ReportExportService
	logger      *zap.Logger
}

// NewAnalyticsHandler creates a new AnalyticsHandler.
func NewAnalyticsHandler(
	salesSvc *service.SalesDashboardService,
	funnelSvc *service.FunnelService,
	userSvc *service.UserAnalyticsService,
	financeSvc *service.FinanceReportService,
	exportSvc *service.ReportExportService,
	logger *zap.Logger,
) *AnalyticsHandler {
	return &AnalyticsHandler{
		salesSvc:   salesSvc,
		funnelSvc:  funnelSvc,
		userSvc:    userSvc,
		financeSvc: financeSvc,
		exportSvc:  exportSvc,
		logger:     logger,
	}
}

// GetSalesDashboard handles GET /analytics/sales/dashboard
func (h *AnalyticsHandler) GetSalesDashboard(c *gin.Context) {
	tenantID := getTenantID(c)
	q := service.SalesDashboardQuery{
		TenantID:    tenantID,
		Granularity: c.DefaultQuery("granularity", "day"),
	}

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}
	q.DateFrom = dateFrom

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}
	q.DateTo = dateTo

	if pt := c.Query("product_type"); pt != "" {
		q.ProductType = pt
	}
	if destID := c.Query("destination_id"); destID != "" {
		id, _ := strconv.ParseInt(destID, 10, 64)
		q.DestinationID = &id
	}
	if supID := c.Query("supplier_id"); supID != "" {
		id, _ := strconv.ParseInt(supID, 10, 64)
		q.SupplierID = &id
	}

	result, err := h.salesSvc.GetDashboard(c.Request.Context(), q)
	if err != nil {
		h.logger.Error("failed to get sales dashboard", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get dashboard data")
		return
	}

	response.OK(c, result)
}

// GetHotProducts handles GET /analytics/sales/hot-products
func (h *AnalyticsHandler) GetHotProducts(c *gin.Context) {
	tenantID := getTenantID(c)
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result, err := h.salesSvc.GetHotProducts(c.Request.Context(), tenantID, days, limit)
	if err != nil {
		h.logger.Error("failed to get hot products", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get hot products")
		return
	}

	response.OK(c, result)
}

// GetFunnel handles GET /analytics/funnel
func (h *AnalyticsHandler) GetFunnel(c *gin.Context) {
	tenantID := getTenantID(c)

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}

	channel := c.Query("channel")
	productType := c.Query("product_type")

	result, err := h.funnelSvc.GetFunnel(c.Request.Context(), tenantID, dateFrom, dateTo, channel, productType)
	if err != nil {
		h.logger.Error("failed to get funnel data", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get funnel data")
		return
	}

	response.OK(c, result)
}

// GetChannelTraffic handles GET /analytics/channels
func (h *AnalyticsHandler) GetChannelTraffic(c *gin.Context) {
	tenantID := getTenantID(c)

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}

	result, err := h.funnelSvc.GetChannelTraffic(c.Request.Context(), tenantID, dateFrom, dateTo)
	if err != nil {
		h.logger.Error("failed to get channel traffic", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get channel traffic")
		return
	}

	response.OK(c, result)
}

// GetUserDashboard handles GET /analytics/users/dashboard
func (h *AnalyticsHandler) GetUserDashboard(c *gin.Context) {
	tenantID := getTenantID(c)

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		dateFrom = time.Now().AddDate(0, -1, 0)
	}

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		dateTo = time.Now()
	}

	result, err := h.userSvc.GetUserDashboard(c.Request.Context(), tenantID, dateFrom, dateTo)
	if err != nil {
		h.logger.Error("failed to get user dashboard", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get user dashboard")
		return
	}

	response.OK(c, result)
}

// GetRFMAnalysis handles GET /analytics/users/rfm
func (h *AnalyticsHandler) GetRFMAnalysis(c *gin.Context) {
	tenantID := getTenantID(c)

	result, err := h.userSvc.GetRFMAnalysis(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to get RFM analysis", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get RFM analysis")
		return
	}

	response.OK(c, result)
}

// GetRetention handles GET /analytics/users/retention
func (h *AnalyticsHandler) GetRetention(c *gin.Context) {
	tenantID := getTenantID(c)

	cohortFrom, err := time.Parse("2006-01-02", c.Query("cohort_date_from"))
	if err != nil {
		cohortFrom = time.Now().AddDate(0, -1, 0)
	}

	cohortTo, err := time.Parse("2006-01-02", c.Query("cohort_date_to"))
	if err != nil {
		cohortTo = time.Now()
	}

	retentionDays, _ := strconv.Atoi(c.DefaultQuery("retention_days", "30"))

	result, err := h.userSvc.GetRetention(c.Request.Context(), tenantID, cohortFrom, cohortTo, retentionDays)
	if err != nil {
		h.logger.Error("failed to get retention", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get retention data")
		return
	}

	response.OK(c, result)
}

// GetRevenueReport handles GET /analytics/finance/revenue-report
func (h *AnalyticsHandler) GetRevenueReport(c *gin.Context) {
	tenantID := getTenantID(c)
	q := service.FinanceReportQuery{
		TenantID:   tenantID,
		ReportType: c.DefaultQuery("report_type", "daily"),
	}

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}
	q.DateFrom = dateFrom

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}
	q.DateTo = dateTo

	result, err := h.financeSvc.GetRevenueReport(c.Request.Context(), q)
	if err != nil {
		h.logger.Error("failed to get revenue report", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get revenue report")
		return
	}

	response.OK(c, result)
}

// GetGrossProfit handles GET /analytics/finance/gross-profit
func (h *AnalyticsHandler) GetGrossProfit(c *gin.Context) {
	tenantID := getTenantID(c)
	q := service.FinanceReportQuery{
		TenantID:  tenantID,
		Dimension: c.DefaultQuery("dimension", "product_type"),
	}

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}
	q.DateFrom = dateFrom

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}
	q.DateTo = dateTo

	result, err := h.financeSvc.GetGrossProfit(c.Request.Context(), q)
	if err != nil {
		h.logger.Error("failed to get gross profit", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get gross profit")
		return
	}

	response.OK(c, result)
}

// GetRefundAnalysis handles GET /analytics/finance/refund-analysis
func (h *AnalyticsHandler) GetRefundAnalysis(c *gin.Context) {
	tenantID := getTenantID(c)

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}

	result, err := h.financeSvc.GetRefundAnalysis(c.Request.Context(), tenantID, dateFrom, dateTo)
	if err != nil {
		h.logger.Error("failed to get refund analysis", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get refund analysis")
		return
	}

	response.OK(c, result)
}

// GetSupplierPerformance handles GET /analytics/suppliers/performance
func (h *AnalyticsHandler) GetSupplierPerformance(c *gin.Context) {
	tenantID := getTenantID(c)

	dateFrom, err := time.Parse("2006-01-02", c.Query("date_from"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_from")
		return
	}

	dateTo, err := time.Parse("2006-01-02", c.Query("date_to"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid date_to")
		return
	}

	result, err := h.financeSvc.GetSupplierPerformance(c.Request.Context(), tenantID, dateFrom, dateTo)
	if err != nil {
		h.logger.Error("failed to get supplier performance", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to get supplier performance")
		return
	}

	response.OK(c, result)
}

// SubmitExport handles POST /analytics/export
func (h *AnalyticsHandler) SubmitExport(c *gin.Context) {
	tenantID := getTenantID(c)

	var req service.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "invalid request body")
		return
	}

	taskID, err := h.exportSvc.SubmitExport(c.Request.Context(), tenantID, req)
	if err != nil {
		h.logger.Error("failed to submit export", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, response.CodeServer, "failed to submit export")
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"code":    0,
		"message": "export task submitted",
		"data": gin.H{
			"task_id": taskID,
		},
		"trace_id": c.GetString("trace_id"),
	})
}

// GetExportStatus handles GET /analytics/export/:task_id
func (h *AnalyticsHandler) GetExportStatus(c *gin.Context) {
	taskID := c.Param("task_id")

	result, err := h.exportSvc.GetExportStatus(c.Request.Context(), taskID)
	if err != nil {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "export task not found")
		return
	}

	response.OK(c, result)
}

// getTenantID extracts tenant_id from the gin context.
func getTenantID(c *gin.Context) int64 {
	if id, exists := c.Get("tenant_id"); exists {
		if tid, ok := id.(int64); ok {
			return tid
		}
	}
	return 1 // default tenant for single-tenant mode
}
