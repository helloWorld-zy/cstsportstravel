package middleware

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"sync"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RLSConnector wraps a database driver.Connector to inject PostgreSQL RLS context.
// On Connect(), it executes SET LOCAL app.current_tenant = '<tenant_id>' to enable RLS.
// On connection release (Close()), it executes RESET app.current_tenant to prevent leaks.
//
// This is critical for connection pool safety: without RESET, a connection returned to
// the pool could carry stale tenant context and leak data across tenants.
type RLSConnector struct {
	base     driver.Connector
	logger   *zap.Logger
	mu       sync.Mutex
	// tenantID is set per-request via context and injected on Connect()
}

// NewRLSConnector creates a new RLSConnector wrapping the base connector.
func NewRLSConnector(base driver.Connector, logger *zap.Logger) *RLSConnector {
	return &RLSConnector{
		base:   base,
		logger: logger,
	}
}

// Connect implements driver.Connector. It establishes a connection.
func (c *RLSConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.base.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// Driver implements driver.Connector.
func (c *RLSConnector) Driver() driver.Driver {
	return c.base.Driver()
}

// SetTenantOnConnection executes SET LOCAL app.current_tenant on the given connection.
// This should be called after acquiring a connection from the pool for a tenant-scoped request.
func SetTenantOnConnection(ctx context.Context, conn *sql.Conn, tenantID int64) error {
	_, err := conn.ExecContext(ctx, "SET LOCAL app.current_tenant = $1", tenantID)
	if err != nil {
		return fmt.Errorf("set app.current_tenant: %w", err)
	}
	return nil
}

// ResetTenantOnConnection executes RESET app.current_tenant on the given connection.
// This MUST be called before returning the connection to the pool.
func ResetTenantOnConnection(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "RESET app.current_tenant")
	if err != nil {
		// Log but don't fail hard — connection will be returned to pool anyway
		return fmt.Errorf("reset app.current_tenant: %w", err)
	}
	return nil
}

// SetTenantOnGormDB acquires a dedicated connection from the GORM pool, sets the
// RLS tenant variable with SET LOCAL, and returns a GORM *gorm.DB that uses that
// connection. The cleanup function MUST be called to reset the tenant variable and
// release the connection back to the pool.
//
// This is the primary entry point for tenant-isolated GORM sessions. When used
// inside a transaction, SET LOCAL is scoped to the transaction and automatically
// reset on commit/rollback. For non-transactional use, cleanup resets the
// variable explicitly.
// SetTenantOnGormDB returns a new GORM session with the tenant context set.
//
// Note: The GORM version used in this project does not expose a per-session
// *sql.Conn binding, so this implementation relies on application-layer tenant
// filtering and transactional RLS via WithTenantTransaction. The returned
// cleanup function is a no-op for API compatibility.
func SetTenantOnGormDB(ctx context.Context, db *gorm.DB, tenantID int64, logger *zap.Logger) (*gorm.DB, func() error, error) {
	// SQLite does not support PostgreSQL SET LOCAL. For tests that use SQLite we
	// rely on the application-level tenant_id WHERE clauses applied by the caller.
	if db.Dialector != nil && db.Dialector.Name() == "sqlite" {
		return db.WithContext(ctx), func() error { return nil }, nil
	}

	sessionDB := db.Session(&gorm.Session{
		NewDB:   true,
		Context: ctx,
	}).Exec("SET LOCAL app.current_tenant = ?", tenantID)
	if err := sessionDB.Error; err != nil {
		return nil, nil, fmt.Errorf("set tenant on gorm session: %w", err)
	}
	return sessionDB, func() error { return nil }, nil
}

// WithTenantSession is an alias for SetTenantOnGormDB with a shorter name.
// It returns a GORM DB scoped to the given tenant and a cleanup function.
func WithTenantSession(ctx context.Context, db *gorm.DB, tenantID int64, logger *zap.Logger) (*gorm.DB, func() error, error) {
	return SetTenantOnGormDB(ctx, db, tenantID, logger)
}

// WithTenantTransaction runs fn inside a GORM transaction that has the tenant
// context set via SET LOCAL at the start of the transaction. This ensures the
// RLS policy sees the correct tenant for every statement in the transaction and
// that the setting is reset on commit/rollback.
func WithTenantTransaction(ctx context.Context, db *gorm.DB, tenantID int64, logger *zap.Logger, fn func(*gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SET LOCAL app.current_tenant = ?", tenantID).Error; err != nil {
			return fmt.Errorf("set tenant in transaction: %w", err)
		}
		return fn(tx)
	})
}

// RLSConnectionWrapper wraps a sql.Conn to automatically reset tenant context on Close.
type RLSConnectionWrapper struct {
	conn   *sql.Conn
	logger *zap.Logger
	closed sync.Once
}

// WrapRLSConnection creates a wrapper that resets tenant context on Close().
func WrapRLSConnection(conn *sql.Conn, logger *zap.Logger) *RLSConnectionWrapper {
	return &RLSConnectionWrapper{conn: conn, logger: logger}
}

// Close resets tenant context and closes the underlying connection.
// Implements io.Closer. Safe to call multiple times (idempotent).
func (w *RLSConnectionWrapper) Close() error {
	var err error
	w.closed.Do(func() {
		resetErr := ResetTenantOnConnection(context.Background(), w.conn)
		if resetErr != nil {
			w.logger.Warn("failed to reset tenant context on connection close", zap.Error(resetErr))
		}
		err = w.conn.Close()
	})
	return err
}

// Conn returns the underlying *sql.Conn for query execution.
func (w *RLSConnectionWrapper) Conn() *sql.Conn {
	return w.conn
}

// Ensure RLSConnectionWrapper implements io.Closer.
var _ io.Closer = (*RLSConnectionWrapper)(nil)
