package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalTicketStorage_WriteAndRead(t *testing.T) {
	dir := t.TempDir()
	storage := NewLocalTicketStorage(dir)

	data := []byte("PDF content")
	path, err := storage.Write(1, 100, "ticket.pdf", data)
	require.NoError(t, err)
	assert.Contains(t, path, "ticket.pdf")

	read, err := storage.ReadTicket(path)
	require.NoError(t, err)
	defer read.Close()

	buf := make([]byte, len(data))
	_, err = read.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, data, buf)
}

func TestLocalTicketStorage_CreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	storage := NewLocalTicketStorage(dir)

	_, err := storage.Write(2, 200, "ticket.pdf", []byte("x"))
	require.NoError(t, err)

	expectedDir := filepath.Join(dir, "2", "200")
	_, err = os.Stat(expectedDir)
	assert.NoError(t, err, "expected tenant/order directory to be created")
}
