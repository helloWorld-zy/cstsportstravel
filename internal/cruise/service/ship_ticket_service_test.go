package service

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestUploadBatch_RejectsZipBomb(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	// Create a highly-compressible file that decompresses to more than the limit.
	big := make([]byte, maxZipUncompressedBytes+1)
	f, err := w.CreateHeader(&zip.FileHeader{
		Name:   "template.xlsx",
		Method: zip.Deflate,
	})
	require.NoError(t, err)
	_, err = f.Write(big)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	svc := NewShipTicketService(nil, nil, nil, nil, zap.NewNop())
	_, err = svc.UploadBatch(1, 1, buf.Bytes())

	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "exceeds maximum"), "expected zip-bomb error, got %v", err)
}
