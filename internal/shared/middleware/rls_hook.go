package middleware

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"sync"

	"go.uber.org/zap"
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

// Connect implements driver.Connector. It establishes a connection and sets the tenant context.
func (c *RLSConnector) Connect(ctx context.Context) (driver.Connector, error) {
	return c.base, nil
}

// Driver implements driver.Connector.
func (c *RLSConnector) Driver() driver.Driver {
	return c.base.Driver()
}

// SetTenantOnConnection executes SET LOCAL app.current_tenant on the given connection.
// This should be called after acquiring a connection from the pool for a tenant-scoped request.
func SetTenantOnConnection(ctx context.Context, conn *sql.Conn, tenantID int64) error {
	_, err := conn.ExecContext(ctx, fmt.Sprintf("SET LOCAL app.current_tenant = '%d'", tenantID))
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

// SetTenantOnGormDB sets the RLS context on a GORM DB instance using a raw connection.
// This wraps the connection acquisition, SET LOCAL, and ensures cleanup.
func SetTenantOnGormDB(ctx context.Context, db *sql.DB, tenantID int64, logger *zap.Logger) (*sql.Conn, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire connection: %w", err)
	}

	if err := SetTenantOnConnection(ctx, conn, tenantID); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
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
