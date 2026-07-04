package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CheckInReminderHandler handles HTTP requests for check-in reminder management.
type CheckInReminderHandler struct {
	svc    *service.CheckInReminderService
	logger *zap.Logger
}

// NewCheckInReminderHandler creates a new CheckInReminderHandler.
func NewCheckInReminderHandler(svc *service.CheckInReminderService, logger *zap.Logger) *CheckInReminderHandler {
	return &CheckInReminderHandler{svc: svc, logger: logger}
}

// TriggerRemindersRequest holds the request body for manually triggering reminders.
type TriggerRemindersRequest struct {
	OrderIDs     []int64 `json:"order_ids" binding:"required,min=1"`
	ReminderType string  `json:"reminder_type" binding:"required,oneof=instant"`
}

// TriggerReminders handles POST /api/v1/admin/checkin-reminders/trigger.
// Allows operators to manually trigger instant reminders for specific orders.
func (h *CheckInReminderHandler) TriggerReminders(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req TriggerRemindersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	sent, err := h.svc.TriggerInstantReminder(tenantID, req.OrderIDs)
	if err != nil {
		h.logger.Error("failed to trigger reminders", zap.Error(err))
		response.ServerError(c, "failed to trigger reminders")
		return
	}

	response.OK(c, gin.H{
		"sent":  sent,
		"total": len(req.OrderIDs),
	})
}

// ListReminders handles GET /api/v1/admin/checkin-reminders.
func (h *CheckInReminderHandler) ListReminders(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	sailingIDStr := c.Query("sailing_id")
	if sailingIDStr == "" {
		// List by order
		orderIDStr := c.Query("order_id")
		if orderIDStr == "" {
			response.BadRequest(c, "sailing_id or order_id is required")
			return
		}
		orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
		if err != nil {
			response.BadRequest(c, "invalid order_id")
			return
		}

		reminders, err := h.svc.ListByOrder(tenantID, orderID)
		if err != nil {
			h.logger.Error("failed to list reminders", zap.Error(err))
			response.ServerError(c, "failed to list reminders")
			return
		}

		response.OK(c, gin.H{"items": reminders})
		return
	}

	// List by sailing
	sailingID, err := strconv.ParseInt(sailingIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid sailing_id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	reminders, total, err := h.svc.ListBySailing(tenantID, sailingID, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list reminders", zap.Error(err))
		response.ServerError(c, "failed to list reminders")
		return
	}

	response.OK(c, gin.H{
		"items":     reminders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
