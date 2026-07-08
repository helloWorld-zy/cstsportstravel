package middleware

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/auth"
	"github.com/travel-booking/server/internal/shared/encryption"
)

func setupMFATestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	err = db.Exec(`DROP TABLE IF EXISTS admin_user`).Error
	require.NoError(t, err)
	err = db.Exec(`CREATE TABLE admin_user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		real_name TEXT NOT NULL,
		phone TEXT,
		email TEXT,
		supplier_id INTEGER,
		status TEXT NOT NULL DEFAULT 'active',
		must_change_password INTEGER NOT NULL DEFAULT 1,
		totp_secret TEXT,
		mfa_enabled INTEGER NOT NULL DEFAULT 0,
		mfa_verified_at DATETIME,
		last_login_at DATETIME,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`).Error
	require.NoError(t, err)

	return db
}

func createTestAdmin(t *testing.T, db *gorm.DB, username string, encryptedSecret string, mfaEnabled bool) {
	t.Helper()
	var mfaVerifiedAt *time.Time
	if mfaEnabled {
		now := time.Now()
		mfaVerifiedAt = &now
	}
	err := db.Exec(
		`INSERT INTO admin_user (username, password_hash, real_name, totp_secret, mfa_enabled, mfa_verified_at) VALUES (?, ?, ?, ?, ?, ?)`,
		username, "hash", username, encryptedSecret, mfaEnabled, mfaVerifiedAt,
	).Error
	require.NoError(t, err)
}

func newMFAEngine(t *testing.T, db *gorm.DB, enc *encryption.Encryptor, totpSvc *auth.TOTPService, defaultDeny bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(ContextKeyUserID, int64(1))
		c.Next()
	})
	r.Use(MFARequired(db, enc, totpSvc, defaultDeny))
	r.PUT("/api/v1/admin/refunds/:id/approve", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

func TestMFARequired_UnenrolledDefaultDeny(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")
	createTestAdmin(t, db, "unenrolled", "", false)

	r := newMFAEngine(t, db, enc, totpSvc, true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Contains(t, body["message"], "MFA enrollment required")
}

func TestMFARequired_UnenrolledAllowFallback(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")
	createTestAdmin(t, db, "unenrolled", "", false)

	r := newMFAEngine(t, db, enc, totpSvc, false)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMFARequired_EnrolledWithoutCode(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")

	secret, err := totpSvc.GenerateSecret()
	require.NoError(t, err)
	encryptedSecret, err := enc.Encrypt(secret)
	require.NoError(t, err)
	createTestAdmin(t, db, "enrolled", encryptedSecret, true)

	r := newMFAEngine(t, db, enc, totpSvc, true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestMFARequired_EnrolledWithValidCode(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")

	secret, err := totpSvc.GenerateSecret()
	require.NoError(t, err)
	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	encryptedSecret, err := enc.Encrypt(secret)
	require.NoError(t, err)
	createTestAdmin(t, db, "enrolled", encryptedSecret, true)

	r := newMFAEngine(t, db, enc, totpSvc, true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	req.Header.Set("X-TOTP-Code", code)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMFARequired_EnrolledWithInvalidCode(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")

	secret, err := totpSvc.GenerateSecret()
	require.NoError(t, err)
	encryptedSecret, err := enc.Encrypt(secret)
	require.NoError(t, err)
	createTestAdmin(t, db, "enrolled", encryptedSecret, true)

	r := newMFAEngine(t, db, enc, totpSvc, true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	req.Header.Set("X-TOTP-Code", "000000")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMFARequired_Unauthenticated(t *testing.T) {
	db := setupMFATestDB(t)
	enc, err := encryption.NewEncryptor(hex.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	totpSvc := auth.NewTOTPService("TravelBooking")

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(MFARequired(db, enc, totpSvc, true))
	r.PUT("/api/v1/admin/refunds/:id/approve", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/refunds/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
