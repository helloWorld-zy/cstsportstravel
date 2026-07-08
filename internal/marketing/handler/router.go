package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/repository"
	"github.com/travel-booking/server/internal/marketing/service"
	"github.com/travel-booking/server/internal/shared/middleware"
)

// RegisterMarketingRoutes registers all marketing-related routes.
func RegisterMarketingRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
	jwtValidator middleware.JWTValidator,
	logger *zap.Logger,
	redis *redis.Client,
	asynqClient *asynq.Client,
	baseURL string,
) {
	// Initialize repositories
	couponRepo := repository.NewCouponRepository(db)
	claimRepo := repository.NewCouponClaimRepository(db)
	activityRepo := repository.NewPromotionActivityRepository(db)

	// Initialize services
	activityEngine := service.NewActivityEngine(activityRepo, db, logger)
	bannerSvc := service.NewBannerService(db, logger)
	recSvc := service.NewRecommendationService(db, logger)
	campaignSvc := service.NewCampaignPageService(db, asynqClient, logger, baseURL)

	// Initialize handlers
	couponHandler := NewCouponHandler(couponRepo, db, logger)
	distributionHandler := NewCouponDistributionHandler(couponRepo, claimRepo, db, redis, logger)
	usageHandler := NewCouponUsageHandler(couponRepo, claimRepo, db, logger)
	analyticsHandler := NewCouponAnalyticsHandler(db, logger)
	activityHandler := NewActivityHandler(activityRepo, db, logger)
	bannerHandler := NewBannerHandler(bannerSvc, logger)
	recHandler := NewRecommendationHandler(recSvc, logger)
	campaignHandler := NewCampaignPageHandler(campaignSvc, logger)
	publicHandler := NewPublicHandler(bannerSvc, recSvc, campaignSvc, logger)

	// ── Admin Coupon Routes ──────────────────────────────────────────────
	adminCoupon := rg.Group("/admin/marketing/coupons")
	adminCoupon.Use(middleware.AuthRequired(jwtValidator))
	adminCoupon.Use(middleware.TenantIsolation())
	{
		adminCoupon.POST("", couponHandler.CreateCoupon)
		adminCoupon.GET("", couponHandler.ListCoupons)
		adminCoupon.GET("/:id", couponHandler.GetCouponDetail)
		adminCoupon.PUT("/:id", couponHandler.UpdateCoupon)
		adminCoupon.GET("/:id/analytics", analyticsHandler.GetCouponAnalytics)
	}

	// ── Admin Promotion Activity Routes ──────────────────────────────────
	adminActivity := rg.Group("/admin/marketing/activities")
	adminActivity.Use(middleware.AuthRequired(jwtValidator))
	adminActivity.Use(middleware.TenantIsolation())
	{
		adminActivity.POST("", activityHandler.CreateActivity)
		adminActivity.GET("", activityHandler.ListActivities)
		adminActivity.GET("/:id", activityHandler.GetActivityDetail)
		adminActivity.PUT("/:id", activityHandler.UpdateActivity)
		adminActivity.POST("/:id/cancel", activityHandler.CancelActivity)
	}

	// ── Admin Banner Routes ──────────────────────────────────────────────
	adminBanner := rg.Group("/admin/marketing/banners")
	adminBanner.Use(middleware.AuthRequired(jwtValidator))
	adminBanner.Use(middleware.TenantIsolation())
	{
		adminBanner.POST("", bannerHandler.CreateBanner)
		adminBanner.GET("", bannerHandler.ListBanners)
		adminBanner.GET("/:id", bannerHandler.GetBanner)
		adminBanner.PUT("/:id", bannerHandler.UpdateBanner)
		adminBanner.DELETE("/:id", bannerHandler.DeleteBanner)
		adminBanner.PUT("/sort", bannerHandler.UpdateBannerSort)
	}

	// ── Admin Recommendation Routes ──────────────────────────────────────
	adminRec := rg.Group("/admin/marketing/recommendations")
	adminRec.Use(middleware.AuthRequired(jwtValidator))
	adminRec.Use(middleware.TenantIsolation())
	{
		adminRec.POST("", recHandler.CreateRecommendation)
		adminRec.GET("", recHandler.ListRecommendations)
		adminRec.GET("/:id", recHandler.GetRecommendation)
		adminRec.PUT("/:id", recHandler.UpdateRecommendation)
		adminRec.DELETE("/:id", recHandler.DeleteRecommendation)
	}

	// ── Admin Campaign Page Routes ───────────────────────────────────────
	adminCampaign := rg.Group("/admin/marketing/campaign-pages")
	adminCampaign.Use(middleware.AuthRequired(jwtValidator))
	adminCampaign.Use(middleware.TenantIsolation())
	{
		adminCampaign.POST("", campaignHandler.CreateCampaignPage)
		adminCampaign.GET("", campaignHandler.ListCampaignPages)
		adminCampaign.GET("/:id", campaignHandler.GetCampaignPage)
		adminCampaign.PUT("/:id", campaignHandler.UpdateCampaignPage)
		adminCampaign.POST("/:id/publish", campaignHandler.PublishCampaignPage)
		adminCampaign.POST("/:id/offline", campaignHandler.OfflineCampaignPage)
		adminCampaign.GET("/:id/preview", campaignHandler.PreviewCampaignPage)
	}

	// ── Public Marketing Routes (no auth required) ───────────────────────
	publicMarketing := rg.Group("/marketing/public")
	publicMarketing.Use(TenantResolutionMiddleware(NewTenantResolver(db), logger))
	{
		publicMarketing.GET("/banners", publicHandler.GetPublicBanners)
		publicMarketing.GET("/recommendations", publicHandler.GetPublicRecommendations)
		publicMarketing.GET("/campaign-pages/:slug", publicHandler.GetPublicCampaignPage)
	}

	// ── User Coupon Routes ───────────────────────────────────────────────
	userCoupon := rg.Group("/coupons")
	userCoupon.Use(middleware.AuthRequired(jwtValidator))
	{
		// Coupon center
		userCoupon.GET("/center", distributionHandler.ListCouponCenter)

		// My coupons
		userCoupon.GET("/mine", distributionHandler.ListMyCoupons)

		// Available coupons for order
		userCoupon.GET("/available", distributionHandler.ListAvailableCoupons)

		// Claim coupon
		userCoupon.POST("/:id/claim", distributionHandler.ClaimCoupon)

		// Validate coupon for order
		userCoupon.POST("/validate", usageHandler.ValidateCoupon)

		// Occupy coupon (when order is placed)
		userCoupon.POST("/occupy", usageHandler.OccupyCoupon)

		// Use coupon (after payment)
		userCoupon.POST("/use", usageHandler.UseCoupon)

		// Return coupon (on refund)
		userCoupon.POST("/return", usageHandler.ReturnCoupon)
	}

	// Suppress unused variable warning
	_ = activityEngine
}
