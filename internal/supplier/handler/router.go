package handler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	orderrepo "github.com/travel-booking/server/internal/order/repository"
	productrepo "github.com/travel-booking/server/internal/product/repository"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/supplier/repository"
	"github.com/travel-booking/server/internal/supplier/service"
)

// RegisterSupplierRoutes registers all supplier-related routes.
func RegisterSupplierRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
	jwtValidator middleware.JWTValidator,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
	settlementSvc *service.SettlementService,
) {
	// Initialize repositories
	supplierRepo := repository.NewSupplierRepository(db)
	qualRepo := repository.NewQualificationRepository(db)
	settlementRepo := repository.NewSettlementRepository(db)
	commissionRepo := repository.NewCommissionRuleRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)

	// Initialize services
	withdrawalSvc := service.NewWithdrawalService(db, balanceRepo, withdrawalRepo)

	// Initialize handlers
	appHandler := NewApplicationHandler(supplierRepo, qualRepo, encryptor, logger)
	auditHandler := NewAuditHandler(supplierRepo, qualRepo, encryptor, logger)
	settlementHandler := NewSettlementHandler(settlementRepo, logger)
	adminSettlementHandler := NewAdminSettlementHandler(settlementSvc, logger)
	withdrawalHandler := NewWithdrawalHandler(supplierRepo, withdrawalSvc, logger)
	commissionHandler := NewCommissionHandler(commissionRepo, logger)
	productRepo := productrepo.NewProductRepository(db, logger)
	orderRepo := orderrepo.NewOrderRepository(db, logger)
	productHandler := NewWorkspaceProductHandler(productRepo, logger)
	orderHandler := NewWorkspaceOrderHandler(orderRepo, logger)

	// ── Public / Supplier Application Routes ──────────────────────────────
	supplierApply := rg.Group("/suppliers")
	{
		supplierApply.POST("/apply", appHandler.SubmitApplication)
		supplierApply.GET("/apply/:applicationNo", appHandler.GetApplicationStatus)
	}

	// ── Admin Supplier Audit Routes ───────────────────────────────────────
	adminSupplier := rg.Group("/admin/suppliers")
	adminSupplier.Use(middleware.AuthRequired(jwtValidator))
	adminSupplier.Use(middleware.TenantIsolation())
	{
		adminSupplier.GET("/applications", auditHandler.ListApplications)
		adminSupplier.GET("/applications/:id", auditHandler.GetApplicationDetail)
		adminSupplier.POST("/applications/:id/audit", auditHandler.AuditApplication)

		// Commission rules
		adminSupplier.GET("/commission-rules", commissionHandler.ListRules)
		adminSupplier.POST("/commission-rules", commissionHandler.CreateRule)
		adminSupplier.PUT("/commission-rules/:id", commissionHandler.UpdateRule)

		// Settlement management (N013)
		adminSupplier.GET("/settlements", adminSettlementHandler.ListSettlements)
		adminSupplier.POST("/settlements/generate", adminSettlementHandler.GenerateSettlement)
		adminSupplier.POST("/settlements/:id/approve", adminSettlementHandler.ApproveSettlement)
		adminSupplier.POST("/settlements/:id/pay", adminSettlementHandler.ExecuteSettlementPayment)
		adminSupplier.POST("/settlements/:id/archive", adminSettlementHandler.ArchiveSettlement)
	}

	// ── Supplier Workspace Routes (require active supplier) ───────────────
	supplierWS := rg.Group("/supplier")
	supplierWS.Use(middleware.AuthRequired(jwtValidator))
	supplierWS.Use(middleware.SupplierDataIsolation(db))
	{
		// Product management
		supplierWS.GET("/products", productHandler.ListProducts)
		supplierWS.POST("/products", productHandler.CreateProduct)
		supplierWS.GET("/products/:id", productHandler.GetProduct)
		supplierWS.PUT("/products/:id", productHandler.UpdateProduct)
		supplierWS.POST("/products/:id/toggle", productHandler.ToggleProductStatus)

		// Order handling
		supplierWS.GET("/orders", orderHandler.ListOrders)
		supplierWS.POST("/orders/:id/confirm", orderHandler.ConfirmOrder)
		supplierWS.GET("/orders/:id", orderHandler.GetOrderDetail)

		// Settlement
		supplierWS.GET("/settlements", settlementHandler.ListSettlements)
		supplierWS.GET("/settlements/:id", settlementHandler.GetSettlementDetail)
		supplierWS.POST("/settlements/:id/confirm", settlementHandler.ConfirmSettlement)

		// Withdrawal
		supplierWS.GET("/withdrawals", withdrawalHandler.ListWithdrawals)
		supplierWS.POST("/withdrawals", withdrawalHandler.ApplyWithdrawal)
	}
}
