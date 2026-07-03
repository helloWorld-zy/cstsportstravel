// Package testutil provides shared test helpers for the travel booking platform.
// It includes database setup, authentication helpers, and common assertions.
package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestDB creates an in-memory SQLite database for testing.
// In production tests, this would connect to a PostgreSQL test database.
func TestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err, "failed to open test database")
	return db
}

// TestRouter creates a Gin engine in test mode with default middleware.
func TestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	return r
}

// AuthToken generates a mock JWT token for testing.
// In production tests, this would sign with RS256.
func AuthToken(userID uint, role string) string {
	// Mock token for testing — real implementation uses JWT RS256
	return fmt.Sprintf("test-token-%d-%s-%d", userID, role, time.Now().Unix())
}

// AdminToken returns a mock admin token.
func AdminToken() string {
	return AuthToken(1, "admin")
}

// SupplierToken returns a mock supplier token for the given supplier ID.
func SupplierToken(supplierID uint) string {
	return AuthToken(supplierID, "supplier")
}

// DistributorToken returns a mock distributor token for the given distributor ID.
func DistributorToken(distributorID uint) string {
	return AuthToken(distributorID, "distributor")
}

// UserToken returns a mock user token for the given user ID.
func UserToken(userID uint) string {
	return AuthToken(userID, "user")
}

// JSONBody marshals v to JSON and returns a bytes.Reader for request bodies.
func JSONBody(t *testing.T, v interface{}) *bytes.Reader {
	t.Helper()
	data, err := json.Marshal(v)
	require.NoError(t, err, "failed to marshal JSON body")
	return bytes.NewReader(data)
}

// AssertJSONResponse checks that the response has the expected status code
// and the JSON body matches the expected structure.
func AssertJSONResponse(t *testing.T, w *httptest.ResponseRecorder, expectedCode int, target interface{}) {
	t.Helper()
	require.Equal(t, expectedCode, w.Code, "unexpected status code: body=%s", w.Body.String())
	if target != nil {
		err := json.Unmarshal(w.Body.Bytes(), target)
		require.NoError(t, err, "failed to unmarshal response body")
	}
}

// APIResponse is the standard API response envelope.
type APIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

// DoRequest performs an HTTP request on the given router and returns the recorder.
func DoRequest(t *testing.T, router *gin.Engine, method, path string, body *bytes.Reader, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reqBody *bytes.Reader
	if body != nil {
		reqBody = body
	} else {
		reqBody = bytes.NewReader([]byte{})
	}
	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// SetupTestTables runs auto-migration for the given models.
func SetupTestTables(t *testing.T, db *gorm.DB, models ...interface{}) {
	t.Helper()
	err := db.AutoMigrate(models...)
	require.NoError(t, err, "failed to auto-migrate test tables")
}

// AssertNoError is a convenience wrapper for require.NoError with context.
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	t.Helper()
	require.NoError(t, err, msgAndArgs...)
}

// AssertEqual is a convenience wrapper for require.Equal.
func AssertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.Equal(t, expected, actual, msgAndArgs...)
}

// AssertTrue is a convenience wrapper for require.True.
func AssertTrue(t *testing.T, value bool, msgAndArgs ...interface{}) {
	t.Helper()
	require.True(t, value, msgAndArgs...)
}

// AssertNotNil is a convenience wrapper for require.NotNil.
func AssertNotNil(t *testing.T, obj interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.NotNil(t, obj, msgAndArgs...)
}

// HTTPTestResponse wraps common response assertions.
type HTTPTestResponse struct {
	T *testing.T
	W *httptest.ResponseRecorder
}

// AssertCode checks the HTTP status code.
func (r *HTTPTestResponse) AssertCode(expected int) *HTTPTestResponse {
	r.T.Helper()
	require.Equal(r.T, expected, r.W.Code, "unexpected status code: body=%s", r.W.Body.String())
	return r
}

// AssertSuccess checks for HTTP 200 with code=0 in the JSON envelope.
func (r *HTTPTestResponse) AssertSuccess() *HTTPTestResponse {
	r.T.Helper()
	require.Equal(r.T, http.StatusOK, r.W.Code)
	var resp APIResponse
	err := json.Unmarshal(r.W.Body.Bytes(), &resp)
	require.NoError(r.T, err)
	require.Equal(r.T, 0, resp.Code, "expected success code=0, got message: %s", resp.Message)
	return r
}

// AssertFail checks for a non-zero code in the JSON envelope.
func (r *HTTPTestResponse) AssertFail() *HTTPTestResponse {
	r.T.Helper()
	var resp APIResponse
	err := json.Unmarshal(r.W.Body.Bytes(), &resp)
	require.NoError(r.T, err)
	require.NotEqual(r.T, 0, resp.Code, "expected failure code, got success")
	return r
}
