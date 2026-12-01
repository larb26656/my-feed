//go:build integration
// +build integration

package bootstrap_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMediaIsPublicWhenAuthenticationIsConfigured(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "legacy-image"), []byte("image"), 0o600))
	app := newTestApp(t, "test-secret", dir)
	defer app.Close()
	// Act
	result := httptest.NewRecorder()
	app.Router.ServeHTTP(result, httptest.NewRequest("GET", "/media/legacy-image", nil))
	// Assert
	require.Equal(t, 200, result.Code)
	require.Equal(t, "image", result.Body.String())
	require.Equal(t, "public, max-age=31536000, immutable", result.Header().Get("Cache-Control"))
}
