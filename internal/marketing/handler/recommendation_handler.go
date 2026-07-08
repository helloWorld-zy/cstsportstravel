// Package handler provides HTTP handlers for the Marketing domain.
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/service"
)

// RecommendationHandler handles recommendation CRUD requests.
type RecommendationHandler struct {
	recService *service.RecommendationService
	logger     *zap.Logger
}

// NewRecommendationHandler creates a new RecommendationHandler.
func NewRecommendationHandler(recService *service.RecommendationService, logger *zap.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		recService: recService,
		logger:     logger,
	}
}

// RecommendationCreateRequest represents the request body for creating a recommendation.
type RecommendationCreateRequest struct {
	Type      string  `json:"type" binding:"required,oneof=product category activity smart"`
	Name      string  `json:"name" binding:"required"`
	TargetIDs []int64 `json:"target_ids"`
	MaxItems  int     `json:"max_items"`
	SortOrder int     `json:"sort_order"`
	Status    string  `json:"status" binding:"omitempty,oneof=active inactive"`
}

// CreateRecommendation handles POST /api/v1/marketing/recommendations
func (h *RecommendationHandler) CreateRecommendation(c *gin.Context) {
	var req RecommendationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	rec := &domain.Recommendation{
		TenantID:  tid,
		Type:      req.Type,
		Name:      req.Name,
		TargetIDs: req.TargetIDs,
		MaxItems:  req.MaxItems,
		SortOrder: req.SortOrder,
		Status:    req.Status,
	}

	if rec.Status == "" {
		rec.Status = "active"
	}
	if rec.MaxItems <= 0 {
		rec.MaxItems = 6
	}

	if err := h.recService.Create(c.Request.Context(), rec); err != nil {
		h.logger.Error("failed to create recommendation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to create recommendation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": rec})
}

// ListRecommendations handles GET /api/v1/marketing/recommendations
func (h *RecommendationHandler) ListRecommendations(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	req := domain.RecommendationListRequest{
		Type:     c.Query("type"),
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	}

	recs, total, err := h.recService.List(c.Request.Context(), tid, req)
	if err != nil {
		h.logger.Error("failed to list recommendations", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to list recommendations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items": recs,
			"total": total,
		},
	})
}

// GetRecommendation handles GET /api/v1/marketing/recommendations/:id
func (h *RecommendationHandler) GetRecommendation(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid recommendation ID"})
		return
	}

	rec, err := h.recService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrRecommendationNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Recommendation not found"})
			return
		}
		h.logger.Error("failed to get recommendation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get recommendation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rec})
}

// UpdateRecommendation handles PUT /api/v1/marketing/recommendations/:id
func (h *RecommendationHandler) UpdateRecommendation(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid recommendation ID"})
		return
	}

	existing, err := h.recService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrRecommendationNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Recommendation not found"})
			return
		}
		h.logger.Error("failed to get recommendation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get recommendation"})
		return
	}

	var req RecommendationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	existing.Type = req.Type
	existing.Name = req.Name
	existing.TargetIDs = req.TargetIDs
	existing.MaxItems = req.MaxItems
	existing.SortOrder = req.SortOrder
	if req.Status != "" {
		existing.Status = req.Status
	}

	if err := h.recService.Update(c.Request.Context(), tid, existing); err != nil {
		h.logger.Error("failed to update recommendation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to update recommendation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": existing})
}

// DeleteRecommendation handles DELETE /api/v1/marketing/recommendations/:id
func (h *RecommendationHandler) DeleteRecommendation(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid recommendation ID"})
		return
	}

	if err := h.recService.Delete(c.Request.Context(), tid, id); err != nil {
		if err == domain.ErrRecommendationNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Recommendation not found"})
			return
		}
		h.logger.Error("failed to delete recommendation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to delete recommendation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Recommendation deleted"})
}
