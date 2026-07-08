// Package service provides cruise business logic.
package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// TicketStorage abstracts the storage backend for ship ticket PDFs.
// A production implementation would upload to an object storage service (OSS/S3);
// this local stub writes files to disk and returns a relative path so no ticket data
// is lost during the transition.
type TicketStorage interface {
	// Write stores the ticket PDF and returns the stored path/URL.
	Write(tenantID, orderID int64, filename string, data []byte) (string, error)
}

// LocalTicketStorage writes ticket PDFs to a local directory.
type LocalTicketStorage struct {
	baseDir string
}

// NewLocalTicketStorage creates a new LocalTicketStorage.
func NewLocalTicketStorage(baseDir string) *LocalTicketStorage {
	return &LocalTicketStorage{baseDir: baseDir}
}

// Write stores the ticket PDF in a tenant/order directory and returns the local path.
func (s *LocalTicketStorage) Write(tenantID, orderID int64, filename string, data []byte) (string, error) {
	dir := filepath.Join(s.baseDir, fmt.Sprintf("%d", tenantID), fmt.Sprintf("%d", orderID))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create ticket directory: %w", err)
	}

	// Add a timestamp prefix to avoid filename collisions on re-upload.
	uniqueName := fmt.Sprintf("%d_%s", time.Now().Unix(), filename)
	path := filepath.Join(dir, uniqueName)

	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", fmt.Errorf("write ticket file: %w", err)
	}

	return path, nil
}

// ReadTicket reads a ticket file by its stored local path.
func (s *LocalTicketStorage) ReadTicket(path string) (io.ReadCloser, error) {
	return os.Open(path)
}

// LocalStoragePath returns the base directory used for local ticket storage.
func (s *LocalTicketStorage) LocalStoragePath() string {
	return s.baseDir
}
