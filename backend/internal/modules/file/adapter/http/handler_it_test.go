//go:build integration
// +build integration

package http_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	filehttp "github.com/larb26656/my-feed/backend/internal/modules/file/adapter/http"
	"github.com/larb26656/my-feed/backend/internal/modules/file/service"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/stretchr/testify/require"
)

func TestMediaServesLegacyPNGAndArbitraryNestedObjects(t *testing.T) {
	// Arrange
	storage := service.New(t.TempDir())
	var pngData bytes.Buffer
	require.NoError(t, png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 1, 1))))
	require.NoError(t, storage.Save(context.Background(), "legacy-id", pngData.Bytes()))
	require.NoError(t, storage.Save(context.Background(), "documents/report.txt", []byte("report")))
	router := httpx.NewRouter()
	filehttp.RegisterRoutes(router.Group("/media"), storage)
	for _, tc := range []struct {
		key, contentType string
		data             []byte
	}{
		{"legacy-id", "image/png", pngData.Bytes()},
		{"documents/report.txt", "text/plain", []byte("report")},
	} {
		t.Run(tc.key, func(t *testing.T) {
			// Act
			result := httptest.NewRecorder()
			router.ServeHTTP(result, httptest.NewRequest("GET", "/media/"+tc.key, nil))
			// Assert
			require.Equal(t, 200, result.Code)
			require.Equal(t, tc.data, result.Body.Bytes())
			require.Contains(t, result.Header().Get("Content-Type"), tc.contentType)
			require.Equal(t, "public, max-age=31536000, immutable", result.Header().Get("Cache-Control"))
		})
	}
	// Act & Assert: HEAD and conditional requests preserve HTTP static semantics.
	head := httptest.NewRecorder()
	router.ServeHTTP(head, httptest.NewRequest("HEAD", "/media/legacy-id", nil))
	require.Equal(t, 200, head.Code)
	require.Empty(t, head.Body.String())
	req := httptest.NewRequest("GET", "/media/legacy-id", nil)
	req.Header.Set("If-Modified-Since", head.Header().Get("Last-Modified"))
	cached := httptest.NewRecorder()
	router.ServeHTTP(cached, req)
	require.Equal(t, 304, cached.Code)
}

func TestMediaDoesNotListDirectoriesOrExposeOutsideFiles(t *testing.T) {
	// Arrange
	dir, outside := t.TempDir(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret"), []byte("private"), 0o600))
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "link")))
	storage := service.New(dir)
	require.NoError(t, storage.Save(context.Background(), "nested/file.txt", []byte("data")))
	router := httpx.NewRouter()
	filehttp.RegisterRoutes(router.Group("/media"), storage)
	for _, url := range []string{"/media/", "/media/nested", "/media/nested/", "/media/missing", "/media/../secret", "/media/%2e%2e/secret", "/media/link/secret"} {
		t.Run(url, func(t *testing.T) {
			// Act
			result := httptest.NewRecorder()
			router.ServeHTTP(result, httptest.NewRequest("GET", url, nil))
			// Assert
			require.Equal(t, 404, result.Code)
			require.Empty(t, result.Header().Get("Cache-Control"))
			require.NotContains(t, result.Body.String(), "private")
		})
	}
}
