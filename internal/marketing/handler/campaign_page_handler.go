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

// CampaignPageHandler handles campaign page requests.
type CampaignPageHandler struct {
	campaignService *service.CampaignPageService
	logger          *zap.Logger
}

// NewCampaignPageHandler creates a new CampaignPageHandler.
func NewCampaignPageHandler(campaignService *service.CampaignPageService, logger *zap.Logger) *CampaignPageHandler {
	return &CampaignPageHandler{
		campaignService: campaignService,
		logger:          logger,
	}
}

// CampaignPageCreateRequest represents the request body for creating a campaign page.
type CampaignPageCreateRequest struct {
	Name       string                     `json:"name" binding:"required"`
	Slug       string                     `json:"slug"`
	Components []domain.ComponentConfig   `json:"components"`
}

// CreateCampaignPage handles POST /api/v1/marketing/campaign-pages
func (h *CampaignPageHandler) CreateCampaignPage(c *gin.Context) {
	var req CampaignPageCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)
	userID, _ := c.Get("user_id")
	uid, _ := userID.(int64)

	page := &domain.CampaignPage{
		TenantID:   tid,
		Name:       req.Name,
		Slug:       req.Slug,
		Components: req.Components,
		CreatedBy:  uid,
	}

	if err := h.campaignService.Create(c.Request.Context(), page); err != nil {
		h.logger.Error("failed to create campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to create campaign page"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": page})
}

// ListCampaignPages handles GET /api/v1/marketing/campaign-pages
func (h *CampaignPageHandler) ListCampaignPages(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	req := domain.CampaignPageListRequest{
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	}

	pages, total, err := h.campaignService.List(c.Request.Context(), tid, req)
	if err != nil {
		h.logger.Error("failed to list campaign pages", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to list campaign pages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items": pages,
			"total": total,
		},
	})
}

// GetCampaignPage handles GET /api/v1/marketing/campaign-pages/:id
func (h *CampaignPageHandler) GetCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid campaign page ID"})
		return
	}

	page, err := h.campaignService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		h.logger.Error("failed to get campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get campaign page"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": page})
}

// UpdateCampaignPage handles PUT /api/v1/marketing/campaign-pages/:id
func (h *CampaignPageHandler) UpdateCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid campaign page ID"})
		return
	}

	existing, err := h.campaignService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		h.logger.Error("failed to get campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get campaign page"})
		return
	}

	var req CampaignPageCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	existing.Name = req.Name
	if req.Slug != "" {
		existing.Slug = req.Slug
	}
	existing.Components = req.Components

	if err := h.campaignService.Update(c.Request.Context(), existing); err != nil {
		if err == domain.ErrCampaignPageNotDraft {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Only draft pages can be updated"})
			return
		}
		h.logger.Error("failed to update campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to update campaign page"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": existing})
}

// PublishCampaignPage handles POST /api/v1/marketing/campaign-pages/:id/publish
func (h *CampaignPageHandler) PublishCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid campaign page ID"})
		return
	}

	var req domain.PublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body for immediate publish
		req = domain.PublishRequest{}
	}

	page, err := h.campaignService.Publish(c.Request.Context(), tid, id, req)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		if err == domain.ErrCampaignPageNotDraft {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Only draft pages can be published"})
			return
		}
		if err == domain.ErrNoComponents {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Cannot publish page without components"})
			return
		}
		h.logger.Error("failed to publish campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to publish campaign page"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"h5_url":      page.H5URL,
			"qr_code_url": page.QRCodeURL,
		},
	})
}

// OfflineCampaignPage handles POST /api/v1/marketing/campaign-pages/:id/offline
func (h *CampaignPageHandler) OfflineCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid campaign page ID"})
		return
	}

	page, err := h.campaignService.Offline(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		if err == domain.ErrCampaignPageNotPublished {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Only published pages can be offlined"})
			return
		}
		h.logger.Error("failed to offline campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to offline campaign page"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": page})
}

// PreviewCampaignPage handles GET /api/v1/marketing/campaign-pages/:id/preview
func (h *CampaignPageHandler) PreviewCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid campaign page ID"})
		return
	}

	page, err := h.campaignService.GetByID(c.Request.Context(), tid, id)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		h.logger.Error("failed to get campaign page for preview", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get campaign page"})
		return
	}

	// Return component config for frontend to render preview
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"name":       page.Name,
			"components": page.Components,
		},
	})
}
