// Package handler provides HTTP handlers for the Cruise domain.
// This file registers all cruise routes for the cruise-service microservice.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// RegisterCruiseRoutes registers all cruise-related routes under the given router group.
// This function is called by cruise-service main.go to wire up the full cruise API.
func RegisterCruiseRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
	rdb *redis.Client,
	logger *zap.Logger,
) {
	// ── Initialize Repositories ───────────────────────────────────────────
	cruiseLineRepo := repository.NewCruiseLineRepository(db)
	cruiseShipRepo := repository.NewCruiseShipRepository(db)
	cabinCategoryRepo := repository.NewCabinCategoryRepository(db)
	cabinRoomRepo := repository.NewCabinRoomRepository(db)
	cruiseFacilityRepo := repository.NewCruiseFacilityRepository(db)
	sailingRepo := repository.NewSailingRepository(db)
	cabinPriceRepo := repository.NewCabinPriceRepository(db)
	cabinInventoryRepo := repository.NewCabinInventoryRepository(db, rdb)
	portOfCallRepo := repository.NewPortOfCallRepository(db)
	checkInDocRepo := repository.NewCheckInDocumentRepository(db)
	shipTicketRepo := repository.NewShipTicketRepository(db)
	checkInReminderRepo := repository.NewCheckInReminderRepository(db)
	cruiseRefundRuleRepo := repository.NewCruiseRefundRuleRepository(db)

	// ── Initialize Services ───────────────────────────────────────────────
	cruiseLineSvc := service.NewCruiseLineService(cruiseLineRepo, logger)
	cruiseShipSvc := service.NewCruiseShipService(cruiseShipRepo, logger)
	cabinCategorySvc := service.NewCabinCategoryService(cabinCategoryRepo, logger)
	cabinRoomSvc := service.NewCabinRoomService(cabinRoomRepo, logger)
	cruiseFacilitySvc := service.NewCruiseFacilityService(cruiseFacilityRepo, logger)
	sailingSvc := service.NewSailingService(sailingRepo, portOfCallRepo, logger)
	cabinPriceSvc := service.NewCabinPriceService(cabinPriceRepo, sailingRepo, cabinCategoryRepo, sailingSvc, logger)
	cabinInventorySvc := service.NewCabinInventoryService(cabinInventoryRepo, sailingRepo, cabinCategoryRepo, rdb, logger)
	checkInDocSvc := service.NewCheckInDocumentService(checkInDocRepo, logger)
	shipTicketSvc := service.NewShipTicketService(shipTicketRepo, logger)
	checkInReminderSvc := service.NewCheckInReminderService(checkInReminderRepo, logger)
	cruiseRefundRuleSvc := service.NewCruiseRefundRuleService(cruiseRefundRuleRepo, logger)
	cruiseSearchSvc := service.NewCruiseSearchService(db, logger)
	bookingSvc := service.NewCruiseBookingService(db, sailingRepo, cabinCategoryRepo, cabinPriceRepo, cabinInventoryRepo, logger)
	addonSvc := service.NewAddonService(db, logger)

	// ── Initialize Handlers ───────────────────────────────────────────────
	cruiseLineHandler := NewCruiseLineHandler(cruiseLineSvc, logger)
	cruiseShipHandler := NewCruiseShipHandler(cruiseShipSvc, logger)
	cabinCategoryHandler := NewCabinCategoryHandler(cabinCategorySvc, logger)
	cabinRoomHandler := NewCabinRoomHandler(cabinRoomSvc, logger)
	cruiseFacilityHandler := NewCruiseFacilityHandler(cruiseFacilitySvc, logger)
	sailingHandler := NewSailingHandler(sailingSvc, logger)
	cabinPriceHandler := NewCabinPriceHandler(cabinPriceSvc, logger)
	cabinInventoryHandler := NewCabinInventoryHandler(cabinInventorySvc, logger)
	checkInDocHandler := NewCheckInDocumentHandler(checkInDocSvc, logger)
	shipTicketHandler := NewShipTicketHandler(shipTicketSvc, logger)
	checkInReminderHandler := NewCheckInReminderHandler(checkInReminderSvc, logger)
	cruiseRefundRuleHandler := NewCruiseRefundRuleHandler(cruiseRefundRuleSvc, logger)
	cruiseSearchHandler := NewCruiseSearchHandler(cruiseSearchSvc, cabinPriceSvc, logger)
	cruiseOrderHandler := NewCruiseOrderHandler(bookingSvc, addonSvc, logger)

	// ── Cruise Lines ──────────────────────────────────────────────────────
	rg.POST("/cruise-lines", cruiseLineHandler.CreateCruiseLine)
	rg.GET("/cruise-lines", cruiseLineHandler.ListCruiseLines)
	rg.GET("/cruise-lines/:id", cruiseLineHandler.GetCruiseLine)
	rg.PUT("/cruise-lines/:id", cruiseLineHandler.UpdateCruiseLine)
	rg.DELETE("/cruise-lines/:id", cruiseLineHandler.DeleteCruiseLine)

	// ── Cruise Ships ──────────────────────────────────────────────────────
	rg.POST("/cruise-ships", cruiseShipHandler.CreateCruiseShip)
	rg.GET("/cruise-ships", cruiseShipHandler.ListCruiseShips)
	rg.GET("/cruise-ships/:id", cruiseShipHandler.GetCruiseShip)
	rg.PUT("/cruise-ships/:id", cruiseShipHandler.UpdateCruiseShip)
	rg.PUT("/cruise-ships/:id/profile", cruiseShipHandler.UpdateProfile)
	rg.PUT("/cruise-ships/:id/checkin-config", cruiseShipHandler.UpdateCheckinConfig)

	// ── Cabin Categories ──────────────────────────────────────────────────
	rg.POST("/cabin-categories", cabinCategoryHandler.CreateCabinCategory)
	rg.GET("/cabin-categories", cabinCategoryHandler.ListCabinCategories)
	rg.GET("/cabin-categories/:id", cabinCategoryHandler.GetCabinCategory)
	rg.PUT("/cabin-categories/:id", cabinCategoryHandler.UpdateCabinCategory)
	rg.DELETE("/cabin-categories/:id", cabinCategoryHandler.DeleteCabinCategory)

	// ── Cabin Rooms ───────────────────────────────────────────────────────
	rg.POST("/cabin-rooms", cabinRoomHandler.CreateCabinRoom)
	rg.POST("/cabin-rooms/import", cabinRoomHandler.ImportCabinRooms)
	rg.GET("/cabin-rooms", cabinRoomHandler.ListCabinRooms)
	rg.GET("/cabin-rooms/:id", cabinRoomHandler.GetCabinRoom)
	rg.DELETE("/cabin-rooms/:id", cabinRoomHandler.DeleteCabinRoom)
	rg.GET("/cabin-rooms/export", cabinRoomHandler.ExportCabinRooms)

	// ── Facilities ────────────────────────────────────────────────────────
	rg.POST("/facilities", cruiseFacilityHandler.CreateFacility)
	rg.GET("/facilities", cruiseFacilityHandler.ListFacilities)
	rg.GET("/facilities/:id", cruiseFacilityHandler.GetFacility)
	rg.PUT("/facilities/:id", cruiseFacilityHandler.UpdateFacility)
	rg.DELETE("/facilities/:id", cruiseFacilityHandler.DeleteFacility)

	// ── Sailings ──────────────────────────────────────────────────────────
	rg.POST("/sailings", sailingHandler.CreateSailing)
	rg.GET("/sailings", sailingHandler.ListSailings)
	rg.GET("/sailings/:id", sailingHandler.GetSailing)
	rg.PUT("/sailings/:id", sailingHandler.UpdateSailing)
	rg.POST("/sailings/from-template", sailingHandler.FromTemplate)
	rg.POST("/sailings/:id/transition", sailingHandler.TransitionSailingStatus)
	rg.PUT("/sailings/:id/ports", sailingHandler.ReplacePortsOfCall)
	rg.GET("/sailings/:id/ports", sailingHandler.GetPortsOfCall)

	// ── Cabin Prices ──────────────────────────────────────────────────────
	rg.PUT("/cabin-prices", cabinPriceHandler.SetPrices)
	rg.GET("/cabin-prices", cabinPriceHandler.GetPrices)
	rg.GET("/cabin-prices/calculate", cabinPriceHandler.CalculatePrice)

	// ── Cabin Inventory ───────────────────────────────────────────────────
	rg.POST("/cabin-inventory", cabinInventoryHandler.CreateInventory)
	rg.GET("/cabin-inventory", cabinInventoryHandler.ListInventory)
	rg.PUT("/cabin-inventory/:id", cabinInventoryHandler.UpdateInventory)
	rg.POST("/cabin-inventory/reserve", cabinInventoryHandler.ReserveInventory)
	rg.POST("/cabin-inventory/release", cabinInventoryHandler.ReleaseInventory)

	// ── Check-in Documents ────────────────────────────────────────────────
	rg.POST("/checkin-documents", checkInDocHandler.UploadDocument)
	rg.GET("/checkin-documents", checkInDocHandler.ListDocuments)
	rg.GET("/checkin-documents/:id", checkInDocHandler.GetDocument)
	rg.GET("/checkin-documents/versions", checkInDocHandler.ListVersions)

	// ── Ship Tickets ──────────────────────────────────────────────────────
	rg.POST("/ship-tickets", shipTicketHandler.UploadTicket)
	rg.POST("/ship-tickets/batch", shipTicketHandler.UploadBatch)
	rg.GET("/ship-tickets/pending", shipTicketHandler.ListPending)
	rg.GET("/ship-tickets", shipTicketHandler.ListTickets)
	rg.GET("/ship-tickets/:id/download", shipTicketHandler.DownloadTicket)

	// ── Check-in Reminders ────────────────────────────────────────────────
	rg.POST("/reminders/trigger", checkInReminderHandler.TriggerReminders)
	rg.GET("/reminders", checkInReminderHandler.ListReminders)

	// ── Cruise Refund Rules ───────────────────────────────────────────────
	rg.POST("/cruise-refund-rules", cruiseRefundRuleHandler.CreateRule)
	rg.GET("/cruise-refund-rules", cruiseRefundRuleHandler.ListRules)
	rg.GET("/cruise-refund-rules/:id", cruiseRefundRuleHandler.GetRule)
	rg.GET("/cruise-refund-rules/sailing/:sailing_id", cruiseRefundRuleHandler.GetBySailingID)
	rg.PUT("/cruise-refund-rules/:id", cruiseRefundRuleHandler.UpdateRule)
	rg.DELETE("/cruise-refund-rules/:id", cruiseRefundRuleHandler.DeleteRule)
	rg.POST("/cruise-refund-rules/sailing/:sailing_id", cruiseRefundRuleHandler.SetSailingRules)
	rg.POST("/cruise-refund-rules/init-defaults", cruiseRefundRuleHandler.InitDefaultRules)
	rg.GET("/cruise-refund-rules/calculate", cruiseRefundRuleHandler.CalculateRefund)
	rg.POST("/cruise-refund-requests", cruiseRefundRuleHandler.SubmitRefund)
	rg.GET("/cruise-refund-requests", cruiseRefundRuleHandler.ListRefundRequests)
	rg.GET("/cruise-refund-requests/:id", cruiseRefundRuleHandler.GetRefundRequest)
	rg.POST("/cruise-refund-requests/:id/review", cruiseRefundRuleHandler.ReviewRefund)

	// ── Cruise Search (C-end public) ──────────────────────────────────────
	rg.GET("/search", cruiseSearchHandler.Search)
	rg.GET("/calendar", cruiseSearchHandler.GetCalendar)
	rg.GET("/ships/:id/detail", cruiseSearchHandler.GetShipDetail)
	rg.GET("/compare", cruiseSearchHandler.GetCabinComparison)
	rg.GET("/price-calc", cruiseSearchHandler.CalculatePrice)

	// ── Cruise Orders ─────────────────────────────────────────────────────
	rg.POST("/orders", cruiseOrderHandler.CreateOrder)
	rg.GET("/addons", cruiseOrderHandler.ListAddons)
}
