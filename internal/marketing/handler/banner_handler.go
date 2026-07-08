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

// BannerHandler handles banner CRUD requests.
type BannerHandler struct {
	bannerService *service.BannerService
	logger        *zap.Logger
}

// NewBannerHandler creates a new BannerHandler.
func NewBannerHandler(bannerService *service.BannerService, logger *zap.Logger) *BannerHandler {
	return &BannerHandler{
		bannerService: bannerService,
		logger:        logger,
	}
}

// BannerCreateRequest represents the request body for creating a banner.
type BannerCreateRequest struct {
	Position  string  `json:"position" binding:"required,oneof=home_top category channel"`
	Title     string  `json:"title"`
	ImageURL  string  `json:"image_url" binding:"required"`
	LinkURL   string  `json:"link_url"`
	StartTime *string `json:"start_time"`
	EndTime   *string `json:"end_time"`
	SortOrder int     `json:"sort_order"`
	Status    string  `json:"status" binding:"omitempty,oneof=active inactive"`
}

// CreateBanner handles POST /api/v1/marketing/banners
func (h *BannerHandler) CreateBanner(c *gin.Context) {
	var req BannerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	banner := &domain.Banner{
		TenantID:  tid,
		Position:  req.Position,
		Title:     req.Title,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		SortOrder: req.SortOrder,
		Status:    req.Status,
	}

	if banner.Status == "" {
		banner.Status = domain.BannerStatusActive
	}

	if err := h.bannerService.Create(c.Request.Context(), banner); err != nil {
		h.logger.Error("failed to create banner", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to create banner"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": banner})
}

// ListBanners handles GET /api/v1/marketing/banners
func (h *BannerHandler) ListBanners(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	req := domain.BannerListRequest{
		Position: c.Query("position"),
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	}

	banners, total, err := h.bannerService.List(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("failed to list banners", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to list banners"})
		return
	}

	// Filter by tenant
	filtered := make([]domain.Banner, 0, len(banners))
	for _, b := range banners {
		if b.TenantID == tid {
			filtered = append(filtered, b)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items": filtered,
			"total": total,
		},
	})
}

// GetBanner handles GET /api/v1/marketing/banners/:id
func (h *BannerHandler) GetBanner(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid banner ID"})
		return
	}

	banner, err := h.bannerService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrBannerNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Banner not found"})
			return
		}
		h.logger.Error("failed to get banner", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get banner"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": banner})
}

// UpdateBanner handles PUT /api/v1/marketing/banners/:id
func (h *BannerHandler) UpdateBanner(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid banner ID"})
		return
	}

	existing, err := h.bannerService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrBannerNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Banner not found"})
			return
		}
		h.logger.Error("failed to get banner", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get banner"})
		return
	}

	var req BannerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	existing.Position = req.Position
	existing.Title = req.Title
	existing.ImageURL = req.ImageURL
	existing.LinkURL = req.LinkURL
	existing.SortOrder = req.SortOrder
	if req.Status != "" {
		existing.Status = req.Status
	}

	if err := h.bannerService.Update(c.Request.Context(), tid, existing); err != nil {
		h.logger.Error("failed to update banner", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to update banner"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": existing})
}

// DeleteBanner handles DELETE /api/v1/marketing/banners/:id
func (h *BannerHandler) DeleteBanner(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid banner ID"})
		return
	}

	if err := h.bannerService.Delete(c.Request.Context(), tid, id); err != nil {
		if err == domain.ErrBannerNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Banner not found"})
			return
		}
		h.logger.Error("failed to delete banner", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to delete banner"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Banner deleted"})
}

// UpdateBannerSort handles PUT /api/v1/marketing/banners/sort
func (h *BannerHandler) UpdateBannerSort(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	var req domain.BannerSortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	if err := h.bannerService.UpdateSortOrder(c.Request.Context(), tid, req.Items); err != nil {
		h.logger.Error("failed to update banner sort", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to update banner sort"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Sort order updated"})
}
