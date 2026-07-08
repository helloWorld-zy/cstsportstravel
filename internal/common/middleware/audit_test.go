package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAuditMiddleware_LogsWriteOperations(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:mem-audit?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = sqlDB.Exec(`CREATE TABLE audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		operator_id INTEGER,
		operator_type TEXT NOT NULL,
		action TEXT NOT NULL,
		target_type TEXT NOT NULL,
		target_id INTEGER,
		detail TEXT,
		ip_address TEXT,
		user_agent TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	require.NoError(t, err)

	router := gin.New()
	router.Use(AuditMiddleware(db))
	router.POST("/api/v1/admin/products", func(c *gin.Context) {
		c.Set("user_id", int64(42))
		c.Set("user_type", "admin")
		c.JSON(http.StatusOK, gin.H{"id": 1})
	})

	body := []byte(`{"name":"test"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/products", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	// Wait for async audit log write
	time.Sleep(100 * time.Millisecond)

	var count int64
	require.NoError(t, db.Model(&AuditLog{}).Count(&count).Error)
	assert.Equal(t, int64(1), count)

	var log AuditLog
	require.NoError(t, db.First(&log).Error)
	assert.Equal(t, "admin", log.OperatorType)
	assert.NotNil(t, log.OperatorID)
	assert.Equal(t, int64(42), *log.OperatorID)
	assert.Equal(t, "POST /api/v1/admin/products", log.Action)
	assert.Equal(t, "products", log.TargetType)
	assert.NotNil(t, log.Detail)
	var detail map[string]interface{}
	require.NoError(t, json.Unmarshal(log.Detail, &detail))
	assert.Equal(t, float64(200), detail["status_code"])
}

func TestAuditMiddleware_SkipsReadOperations(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:mem-audit-read?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = sqlDB.Exec(`CREATE TABLE audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		operator_id INTEGER,
		operator_type TEXT NOT NULL,
		action TEXT NOT NULL,
		target_type TEXT NOT NULL,
		target_id INTEGER,
		detail TEXT,
		ip_address TEXT,
		user_agent TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	require.NoError(t, err)

	router := gin.New()
	router.Use(AuditMiddleware(db))
	router.GET("/api/v1/admin/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []int{}})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/products", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	time.Sleep(100 * time.Millisecond)
	var count int64
	require.NoError(t, db.Model(&AuditLog{}).Count(&count).Error)
	assert.Equal(t, int64(0), count)
}
