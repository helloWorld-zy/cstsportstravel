// Package handler provides HTTP handlers for the Marketing domain.
package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/service"
	"github.com/travel-booking/server/internal/tenant/model"
)

func setupPublicHandlerTest(t *testing.T) (*gin.Engine, *service.CampaignPageService) {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&domain.CampaignPage{})
	require.NoError(t, err)

	campaignSvc := service.NewCampaignPageService(db, nil, zap.NewNop(), "https://example.com")
	bannerSvc := service.NewBannerService(db, zap.NewNop())
	recSvc := service.NewRecommendationService(db, zap.NewNop())
	publicH := NewPublicHandler(bannerSvc, recSvc, campaignSvc, zap.NewNop())

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/campaign-pages/:slug", func(c *gin.Context) {
		c.Set("tenant_id", int64(1))
		publicH.GetPublicCampaignPage(c)
	})

	return r, campaignSvc
}

func TestPublicHandler_GetPublicCampaignPage_EscapesProps(t *testing.T) {
	router, campaignSvc := setupPublicHandlerTest(t)
	ctx := context.Background()

	page := &domain.CampaignPage{
		TenantID: 1,
		Name:     "<b>Page</b>",
		Slug:     "summer-sale",
		Components: domain.ComponentConfigArray{
			{Type: domain.ComponentTypeBanner, Order: 1, Props: map[string]interface{}{
				"title":       "<script>alert(1)</script>",
				"image_url":   "https://example.com?x=<script>",
				"description": "<p>desc</p>",
			}},
		},
		Status: domain.CampaignPageStatusPublished,
	}
	require.NoError(t, campaignSvc.Create(ctx, page))

	req := httptest.NewRequest(http.MethodGet, "/campaign-pages/summer-sale", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var respBody struct {
		Code int `json:"code"`
		Data struct {
			Name       string                      `json:"name"`
			Components domain.ComponentConfigArray `json:"components"`
			SEO        domain.CampaignPageSEO      `json:"seo"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &respBody))
	require.Equal(t, 0, respBody.Code)

	assert.Equal(t, "&lt;b&gt;Page&lt;/b&gt;", respBody.Data.Name)
	require.Len(t, respBody.Data.Components, 1)
	comp := respBody.Data.Components[0]
	assert.Equal(t, "&amp;lt;script&amp;gt;alert(1)&amp;lt;/script&amp;gt;", comp.Props["title"])
	assert.Equal(t, "https://example.com?x=&amp;lt;script&amp;gt;", comp.Props["image_url"])
	assert.Equal(t, "&amp;lt;p&amp;gt;desc&amp;lt;/p&amp;gt;", comp.Props["description"])
	assert.Equal(t, "&amp;lt;script&amp;gt;alert(1)&amp;lt;/script&amp;gt;", respBody.Data.SEO.Title)
	assert.Equal(t, "https://example.com?x=&amp;amp;lt;script&amp;amp;gt;", respBody.Data.SEO.Image)
	assert.Equal(t, "&amp;amp;lt;p&amp;amp;gt;desc&amp;amp;lt;/p&amp;amp;gt;", respBody.Data.SEO.Description)
}

func TestPublicHandler_GetPublicCampaignPage_NotFound(t *testing.T) {
	router, _ := setupPublicHandlerTest(t)

	req := httptest.NewRequest(http.MethodGet, "/campaign-pages/missing", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// stubTenantResolver is a test double for the tenant resolution middleware.
type stubTenantResolver struct {
	byID     map[int64]*model.Tenant
	byDomain map[string]*model.Tenant
}

func (r *stubTenantResolver) FindByID(id int64) (*model.Tenant, error) {
	return r.byID[id], nil
}

func (r *stubTenantResolver) FindByDomain(domain string) (*model.Tenant, error) {
	return r.byDomain[domain], nil
}

func setupPublicTenantTest(t *testing.T) (*gin.Engine, *service.BannerService) {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.Banner{}))

	bannerSvc := service.NewBannerService(db, zap.NewNop())
	publicH := NewPublicHandler(bannerSvc, nil, nil, zap.NewNop())

	gin.SetMode(gin.TestMode)
	r := gin.New()
	resolver := &stubTenantResolver{
		byID: map[int64]*model.Tenant{
			2: {ID: 2, Status: model.TenantStatusActive},
			3: {ID: 3, Status: model.TenantStatusActive},
		},
		byDomain: map[string]*model.Tenant{
			"tenant2.example.com": {ID: 2, Status: model.TenantStatusActive},
			"tenant3.example.com": {ID: 3, Status: model.TenantStatusActive},
		},
	}
	r.GET("/marketing/public/banners", TenantResolutionMiddleware(resolver, zap.NewNop()), publicH.GetPublicBanners)

	return r, bannerSvc
}

func TestPublicHandler_TenantResolution_FromHeader(t *testing.T) {
	router, bannerSvc := setupPublicTenantTest(t)
	ctx := context.Background()

	require.NoError(t, bannerSvc.Create(ctx, &domain.Banner{
		TenantID: 2,
		Position: domain.BannerPositionHomeTop,
		Title:    "Tenant 2 Banner",
		ImageURL: "https://example.com/t2.jpg",
		Status:   domain.BannerStatusActive,
	}))
	require.NoError(t, bannerSvc.Create(ctx, &domain.Banner{
		TenantID: 3,
		Position: domain.BannerPositionHomeTop,
		Title:    "Tenant 3 Banner",
		ImageURL: "https://example.com/t3.jpg",
		Status:   domain.BannerStatusActive,
	}))

	req := httptest.NewRequest(http.MethodGet, "/marketing/public/banners?position=home_top", nil)
	req.Header.Set("X-Tenant-ID", "2")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var respBody struct {
		Code int `json:"code"`
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &respBody))
	require.Len(t, respBody.Data, 1)
	assert.Equal(t, "Tenant 2 Banner", respBody.Data[0].Title)
}

func TestPublicHandler_TenantResolution_FromDomainHeader(t *testing.T) {
	router, bannerSvc := setupPublicTenantTest(t)
	ctx := context.Background()

	require.NoError(t, bannerSvc.Create(ctx, &domain.Banner{
		TenantID: 3,
		Position: domain.BannerPositionHomeTop,
		Title:    "Tenant 3 Banner",
		ImageURL: "https://example.com/t3.jpg",
		Status:   domain.BannerStatusActive,
	}))

	req := httptest.NewRequest(http.MethodGet, "/marketing/public/banners?position=home_top", nil)
	req.Header.Set("X-Tenant-Domain", "tenant3.example.com")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var respBody struct {
		Code int `json:"code"`
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &respBody))
	require.Len(t, respBody.Data, 1)
	assert.Equal(t, "Tenant 3 Banner", respBody.Data[0].Title)
}

func TestPublicHandler_TenantResolution_FromHost(t *testing.T) {
	router, bannerSvc := setupPublicTenantTest(t)
	ctx := context.Background()

	require.NoError(t, bannerSvc.Create(ctx, &domain.Banner{
		TenantID: 2,
		Position: domain.BannerPositionHomeTop,
		Title:    "Tenant 2 Host Banner",
		ImageURL: "https://example.com/t2.jpg",
		Status:   domain.BannerStatusActive,
	}))

	req := httptest.NewRequest(http.MethodGet, "/marketing/public/banners?position=home_top", nil)
	req.Host = "tenant2.example.com:8080"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var respBody struct {
		Code int `json:"code"`
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &respBody))
	require.Len(t, respBody.Data, 1)
	assert.Equal(t, "Tenant 2 Host Banner", respBody.Data[0].Title)
}
