// Package handler provides HTTP handlers for the Marketing domain.
package handler

import (
	"html"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/service"
)

// PublicHandler handles C-side public marketing API requests.
// These endpoints do not require authentication.
type PublicHandler struct {
	bannerService         *service.BannerService
	recommendationService *service.RecommendationService
	campaignService       *service.CampaignPageService
	logger                *zap.Logger
}

// NewPublicHandler creates a new PublicHandler.
func NewPublicHandler(
	bannerService *service.BannerService,
	recommendationService *service.RecommendationService,
	campaignService *service.CampaignPageService,
	logger *zap.Logger,
) *PublicHandler {
	return &PublicHandler{
		bannerService:         bannerService,
		recommendationService: recommendationService,
		campaignService:       campaignService,
		logger:                logger,
	}
}

// GetPublicBanners handles GET /api/v1/marketing/public/banners
// Returns active banners for a given position, filtered by display time.
func (h *PublicHandler) GetPublicBanners(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	position := c.DefaultQuery("position", "home_top")

	banners, err := h.bannerService.GetActiveBanners(c.Request.Context(), tid, position)
	if err != nil {
		h.logger.Error("failed to get public banners", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get banners"})
		return
	}

	// Filter out fields not needed by C-side
	type BannerPublicView struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		ImageURL  string `json:"image_url"`
		LinkURL   string `json:"link_url"`
		SortOrder int    `json:"sort_order"`
	}
	items := make([]BannerPublicView, 0, len(banners))
	for _, b := range banners {
		items = append(items, BannerPublicView{
			ID:        b.ID,
			Title:     b.Title,
			ImageURL:  b.ImageURL,
			LinkURL:   b.LinkURL,
			SortOrder: b.SortOrder,
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": items})
}

// GetPublicRecommendations handles GET /api/v1/marketing/public/recommendations
// Returns active recommendations for C-side display.
func (h *PublicHandler) GetPublicRecommendations(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	recType := c.Query("type")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))

	recs, err := h.recommendationService.GetActiveRecommendations(c.Request.Context(), tid, recType, limit)
	if err != nil {
		h.logger.Error("failed to get public recommendations", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get recommendations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": recs})
}

// GetPublicCampaignPage handles GET /api/v1/marketing/public/campaign-pages/:slug
// Returns a published campaign page's component config for C-side SSR rendering.
// Handles data source failures (expired coupons/offline products) by skipping invalid components.
func (h *PublicHandler) GetPublicCampaignPage(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	tid, _ := tenantID.(int64)

	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Missing slug"})
		return
	}

	page, err := h.campaignService.GetBySlug(c.Request.Context(), tid, slug)
	if err != nil {
		if err == domain.ErrCampaignPageNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Campaign page not found"})
			return
		}
		h.logger.Error("failed to get public campaign page", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Failed to get campaign page"})
		return
	}

	// Sanitize component props before returning to public clients.
	for i := range page.Components {
		page.Components[i].Props = domain.EscapeComponentStrings(page.Components[i].Props)
	}

	// Build SEO metadata from first banner component or page name.
	seo := domain.CampaignPageSEO{
		Title: html.EscapeString(page.Name),
	}
	for _, comp := range page.Components {
		if comp.Type == domain.ComponentTypeBanner {
			if title, ok := comp.Props["title"].(string); ok && title != "" {
				seo.Title = title
			}
			if imageURL, ok := comp.Props["image_url"].(string); ok {
				seo.Image = html.EscapeString(imageURL)
			}
			if description, ok := comp.Props["description"].(string); ok {
				seo.Description = html.EscapeString(description)
			}
			break
		}
	}

	resp := domain.CampaignPagePublicResponse{
		Name:       html.EscapeString(page.Name),
		Components: page.Components,
		SEO:        seo,
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}
