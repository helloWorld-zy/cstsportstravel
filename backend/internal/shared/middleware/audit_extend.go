// T178c: Extended audit logging for all new supplier/distribution/visa domain operations.
//
// This middleware captures audit trail entries for every state-changing operation
// in the new domains, including:
// - Supplier: application, audit, product, settlement, withdrawal
// - Distribution: application, audit, commission, withdrawal, anti-fraud
// - Visa: material submission, status change, progress update
package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditLogEntry represents a single audit log record.
type AuditLogEntry struct {
	Timestamp   time.Time   `json:"timestamp"`
	TraceID     string      `json:"trace_id"`
	UserID      uint        `json:"user_id"`
	Role        string      `json:"role"`
	Action      string      `json:"action"`
	Resource    string      `json:"resource"`
	ResourceID  string      `json:"resource_id"`
	Method      string      `json:"method"`
	Path        string      `json:"path"`
	StatusCode  int         `json:"status_code"`
	IPAddress   string      `json:"ip_address"`
	UserAgent   string      `json:"user_agent"`
	RequestBody string      `json:"request_body,omitempty"`
	MFAVerified bool        `json:"mfa_verified"`
	Duration    int64       `json:"duration_ms"`
	SupplierID  *uint       `json:"supplier_id,omitempty"`
	DistributorID *uint     `json:"distributor_id,omitempty"`
	Extra       interface{} `json:"extra,omitempty"`
}

// AuditExtendMiddleware creates a middleware that logs all operations in new domains.
func AuditExtendMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Read request body for audit (with size limit)
		var bodyBytes []byte
		if c.Request.Body != nil && isAuditWorthy(c.Request.URL.Path) {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			// Limit body to 10KB for audit log
			if len(bodyBytes) > 10240 {
				bodyBytes = bodyBytes[:10240]
			}
		}

		// Process request
		c.Next()

		duration := time.Since(start)

		// Only audit new domain operations
		if !isAuditWorthy(c.Request.URL.Path) {
			return
		}

		entry := AuditLogEntry{
			Timestamp:   start,
			TraceID:     c.GetString("trace_id"),
			UserID:      getUintFromContext(c, "user_id"),
			Role:        c.GetString("role"),
			Action:      determineAction(c.Request.Method, c.Request.URL.Path),
			Resource:    determineResource(c.Request.URL.Path),
			ResourceID:  c.Param("id"),
			Method:      c.Request.Method,
			Path:        c.Request.URL.Path,
			StatusCode:  c.Writer.Status(),
			IPAddress:   c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			MFAVerified: c.GetBool("mfa_verified"),
			Duration:    duration.Milliseconds(),
			SupplierID:  getOptionalUint(c, "supplier_id"),
			DistributorID: getOptionalUint(c, "distributor_id"),
		}

		if len(bodyBytes) > 0 {
			entry.RequestBody = string(bodyBytes)
		}

		// Log to structured logger (Zap → Loki in production)
		logger.Info("audit",
			zap.Time("timestamp", entry.Timestamp),
			zap.String("trace_id", entry.TraceID),
			zap.Uint("user_id", entry.UserID),
			zap.String("role", entry.Role),
			zap.String("action", entry.Action),
			zap.String("resource", entry.Resource),
			zap.String("resource_id", entry.ResourceID),
			zap.String("method", entry.Method),
			zap.String("path", entry.Path),
			zap.Int("status_code", entry.StatusCode),
			zap.String("ip_address", entry.IPAddress),
			zap.Bool("mfa_verified", entry.MFAVerified),
			zap.Int64("duration_ms", entry.Duration),
		)
	}
}

// isAuditWorthy checks if the path is in the new domains that need audit logging.
func isAuditWorthy(path string) bool {
	auditPrefixes := []string{
		"/api/v2/suppliers/",
		"/api/v2/admin/suppliers/",
		"/api/v2/supplier/",
		"/api/v2/distributors/",
		"/api/v2/admin/distributors/",
		"/api/v2/distributor/",
		"/api/v2/visa/",
		"/api/v2/admin/visa/",
		"/api/v2/admin/finance/",
		"/api/v2/admin/refunds/",
		"/api/v2/admin/permissions/",
		"/api/v2/payments/refund",
	}
	for _, prefix := range auditPrefixes {
		if len(path) >= len(prefix) && path[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// determineAction maps HTTP method + path to an audit action string.
func determineAction(method, path string) string {
	switch method {
	case "POST":
		return "create"
	case "PUT", "PATCH":
		return "update"
	case "DELETE":
		return "delete"
	case "GET":
		return "read"
	default:
		return method
	}
}

// determineResource extracts the resource type from the URL path.
func determineResource(path string) string {
	segments := []string{"suppliers", "distributors", "visa", "settlements", "withdrawals", "commissions", "payments", "refunds"}
	for _, seg := range segments {
		if contains(path, seg) {
			return seg
		}
	}
	return "unknown"
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func getUintFromContext(c *gin.Context, key string) uint {
	if val, exists := c.Get(key); exists {
		if u, ok := val.(uint); ok {
			return u
		}
	}
	return 0
}

func getOptionalUint(c *gin.Context, key string) *uint {
	if val, exists := c.Get(key); exists {
		if u, ok := val.(uint); ok {
			return &u
		}
	}
	return nil
}

// AuditLogJSON marshals an audit entry to JSON for storage.
func AuditLogJSON(entry AuditLogEntry) ([]byte, error) {
	return json.Marshal(entry)
}
