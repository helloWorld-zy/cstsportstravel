// Package handler provides HTTP handlers for the Order domain.
package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/order/service"
	productrepo "github.com/travel-booking/server/internal/product/repository"
	"github.com/travel-booking/server/internal/shared/validation"
)

// PassportHandler handles HTTP requests for passport management.
type PassportHandler struct {
	passportSvc *service.PassportService
	ocrAdapter  service.OCRAdapter
	countryRepo *productrepo.CountryRepository
	logger      *zap.Logger
}

// NewPassportHandler creates a new PassportHandler.
func NewPassportHandler(passportSvc *service.PassportService, ocrAdapter service.OCRAdapter, countryRepo *productrepo.CountryRepository, logger *zap.Logger) *PassportHandler {
	return &PassportHandler{
		passportSvc: passportSvc,
		ocrAdapter:  ocrAdapter,
		countryRepo: countryRepo,
		logger:      logger,
	}
}

// CreatePassportRequest holds the request body for creating passport info.
type CreatePassportRequest struct {
	NameCN         string `json:"name_cn" binding:"required"`
	NamePinyin     string `json:"name_pinyin" binding:"required"`
	PassportNumber string `json:"passport_number" binding:"required"`
	PassportExpiry string `json:"passport_expiry" binding:"required"` // YYYY-MM-DD
	IssuePlace     string `json:"issue_place"`
	Nationality    string `json:"nationality" binding:"required"`
	Gender         string `json:"gender"`
	BirthDate      string `json:"birth_date"` // YYYY-MM-DD
	IsDefault      bool   `json:"is_default"`
}

// CreatePassport handles POST /api/v2/passports.
func (h *PassportHandler) CreatePassport(c *gin.Context) {
	var req CreatePassportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "user not authenticated")
		return
	}
	tenantID := middleware.GetTenantID(c)

	// Parse passport expiry
	expiry, err := time.Parse("2006-01-02", req.PassportExpiry)
	if err != nil {
		response.BadRequest(c, "invalid passport_expiry format, expected YYYY-MM-DD")
		return
	}

	// Validate passport expiry - at least 6 months from now
	minExpiry := time.Now().AddDate(0, 6, 0)
	if expiry.Before(minExpiry) {
		response.BusinessError(c, 2010, "您的护照有效期不足6个月，建议换发后再预订")
		return
	}

	passport, err := h.passportSvc.Create(tenantID, userID, service.UpsertPassportInput{
		NameCN:         req.NameCN,
		NamePinyin:     req.NamePinyin,
		PassportNumber: req.PassportNumber,
		PassportExpiry: req.PassportExpiry,
		IssuePlace:     req.IssuePlace,
		Nationality:    req.Nationality,
		Gender:         req.Gender,
		BirthDate:      req.BirthDate,
		IsDefault:      req.IsDefault,
	})
	if err != nil {
		h.logger.Error("failed to create passport", zap.Int64("user_id", userID), zap.Error(err))
		response.ServerError(c, "创建护照信息失败")
		return
	}

	response.Created(c, passport)
}

// ValidatePassportExpiryRequest holds the request for passport expiry validation.
type ValidatePassportExpiryRequest struct {
	PassportExpiry string `json:"passport_expiry" binding:"required"` // YYYY-MM-DD
	ReturnDate     string `json:"return_date" binding:"required"`     // YYYY-MM-DD
	CountryID      int64  `json:"country_id"`
}

// ValidatePassportExpiry handles POST /api/v2/passport/validate-expiry.
// Validates if passport validity covers return date + required months (default 6).
func (h *PassportHandler) ValidatePassportExpiry(c *gin.Context) {
	var req ValidatePassportExpiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	expiry, err := time.Parse("2006-01-02", req.PassportExpiry)
	if err != nil {
		response.BadRequest(c, "invalid passport_expiry format")
		return
	}

	returnDate, err := time.Parse("2006-01-02", req.ReturnDate)
	if err != nil {
		response.BadRequest(c, "invalid return_date format")
		return
	}

	// Default to 6 months requirement, or the destination country's configured
	// PassportValidityMonths when country_id is provided (R076).
	requiredMonths := 6
	tenantID := middleware.GetTenantID(c)
	if req.CountryID > 0 && h.countryRepo != nil {
		if country, err := h.countryRepo.FindByID(tenantID, req.CountryID); err == nil && country.PassportValidityMonths > 0 {
			requiredMonths = country.PassportValidityMonths
		}
	}

	if err := validation.PassportExpiryValid(expiry, returnDate, requiredMonths); err != nil {
		response.BusinessError(c, 2010, err.Error())
		return
	}

	response.OK(c, gin.H{
		"valid":            true,
		"passport_expiry":  req.PassportExpiry,
		"return_date":      req.ReturnDate,
		"required_months":  requiredMonths,
	})
}

// OCRPassport handles POST /api/v2/passport/ocr.
// Performs OCR recognition on a passport photo.
func (h *PassportHandler) OCRPassport(c *gin.Context) {
	file, _, err := c.Request.FormFile("image")
	if err != nil {
		response.BadRequest(c, "image file required")
		return
	}
	defer file.Close()

	result, err := h.ocrAdapter.RecognizePassport(c.Request.Context(), file)
	if err != nil {
		h.logger.Error("OCR recognition failed", zap.Error(err))
		response.ServerError(c, "OCR recognition failed")
		return
	}

	if !result.Success {
		response.BusinessError(c, 2011, result.ErrorMessage)
		return
	}

	response.OK(c, result)
}

// GetPassportList handles GET /api/v2/passports.
// Returns user's saved passport info list.
func (h *PassportHandler) GetPassportList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "user not authenticated")
		return
	}
	tenantID := middleware.GetTenantID(c)

	passports, err := h.passportSvc.List(tenantID, userID)
	if err != nil {
		h.logger.Error("failed to list passports", zap.Int64("user_id", userID), zap.Error(err))
		response.ServerError(c, "获取护照信息失败")
		return
	}

	response.OK(c, passports)
}

