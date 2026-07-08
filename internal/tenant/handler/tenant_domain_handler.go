package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantDomainHandler handles tenant custom domain management.
type TenantDomainHandler struct {
	repo   *repository.TenantDomainRepository
	logger *zap.Logger
}

// NewTenantDomainHandler creates a new TenantDomainHandler.
func NewTenantDomainHandler(repo *repository.TenantDomainRepository, logger *zap.Logger) *TenantDomainHandler {
	return &TenantDomainHandler{repo: repo, logger: logger}
}

// CreateDomainRequest represents a request to add a tenant domain.
type CreateDomainRequest struct {
	Domain     string `json:"domain" binding:"required,fqdn"`
	IsPrimary  bool   `json:"is_primary"`
	SSLEnabled bool   `json:"ssl_enabled"`
}

// CreateDomain handles POST /api/v1/platform/tenants/:id/domains.
func (h *TenantDomainHandler) CreateDomain(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	var req CreateDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	domain := &model.TenantDomain{
		TenantID:   id,
		Domain:     req.Domain,
		IsPrimary:  req.IsPrimary,
		SSLEnabled: req.SSLEnabled,
		Status:     model.TenantDomainStatusActive,
	}
	if err := h.repo.Create(domain); err != nil {
		h.logger.Error("failed to create tenant domain", zap.Error(err))
		response.ServerError(c, "failed to create domain")
		return
	}

	response.Created(c, gin.H{"id": domain.ID, "domain": domain.Domain, "is_primary": domain.IsPrimary})
}

// ListDomains handles GET /api/v1/platform/tenants/:id/domains.
func (h *TenantDomainHandler) ListDomains(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	domains, err := h.repo.ListByTenant(id)
	if err != nil {
		h.logger.Error("failed to list tenant domains", zap.Error(err))
		response.ServerError(c, "failed to list domains")
		return
	}

	response.OK(c, gin.H{"domains": domains})
}

// SetPrimaryDomain handles POST /api/v1/platform/tenants/:id/domains/:domainId/primary.
func (h *TenantDomainHandler) SetPrimaryDomain(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	domainID, err := strconv.ParseInt(c.Param("domainId"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid domain id")
		return
	}

	if err := h.repo.SetPrimary(tenantID, domainID); err != nil {
		h.logger.Error("failed to set primary domain", zap.Error(err))
		response.ServerError(c, "failed to set primary domain")
		return
	}

	response.OKMessage(c, "primary domain set")
}

// DeleteDomain handles DELETE /api/v1/platform/tenants/:id/domains/:domainId.
func (h *TenantDomainHandler) DeleteDomain(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	domainID, err := strconv.ParseInt(c.Param("domainId"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid domain id")
		return
	}

	if err := h.repo.Delete(tenantID, domainID); err != nil {
		h.logger.Error("failed to delete tenant domain", zap.Error(err))
		response.ServerError(c, "failed to delete domain")
		return
	}

	response.OKMessage(c, "domain deleted")
}

// ResolveTenantByDomain resolves a tenant by Host / X-Tenant-Domain header for public middleware.
func (h *TenantDomainHandler) ResolveTenantByDomain(c *gin.Context) {
	domain := c.GetHeader("X-Tenant-Domain")
	if domain == "" {
		domain = c.Request.Host
	}
	if domain == "" {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "missing domain")
		return
	}

	d, err := h.repo.FindByDomain(domain)
	if err != nil {
		response.NotFound(c, "tenant domain not found")
		return
	}

	response.OK(c, gin.H{"tenant_id": d.TenantID, "domain": d.Domain})
}

// RegisterDomainRoutes wires the domain management routes into the tenant admin group.
func RegisterDomainRoutes(rg *gin.RouterGroup, repo *repository.TenantDomainRepository, logger *zap.Logger) {
	h := NewTenantDomainHandler(repo, logger)
	admin := rg.Group("/:id/domains")
	{
		admin.POST("", h.CreateDomain)
		admin.GET("", h.ListDomains)
		admin.POST("/:domainId/primary", h.SetPrimaryDomain)
		admin.DELETE("/:domainId", h.DeleteDomain)
	}
}
