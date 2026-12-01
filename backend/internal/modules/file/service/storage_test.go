package service_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/file/service"
	"github.com/stretchr/testify/require"
)

func TestStorageSupportsLegacyAndNestedObjectKeys(t *testing.T) {
	for _, key := range []string{uuid.NewString(), "source-images/new.jpg", "documents/report.pdf"} {
		t.Run(key, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			storage := service.New(filepath.Join(t.TempDir(), "uploads"))
			data := []byte("arbitrary file contents")
			// Act
			require.NoError(t, storage.Save(ctx, key, data))
			got, err := storage.Read(ctx, key)
			// Assert
			require.NoError(t, err)
			require.Equal(t, data, got)
			require.NoError(t, storage.Delete(ctx, key))
			_, err = storage.Read(ctx, key)
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}

func TestStorageRejectsInvalidKeys(t *testing.T) {
	for _, key := range []string{"", ".", "..", "../outside", "/absolute", "a/../b", "a//b", "a/", "a\\b"} {
		t.Run(key, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			storage := service.New(t.TempDir())
			// Act & Assert
			require.Error(t, storage.Save(ctx, key, []byte("data")))
			_, err := storage.Read(ctx, key)
			require.Error(t, err)
			require.Error(t, storage.Delete(ctx, key))
		})
	}
}

func TestStorageCannotEscapeThroughSymlinks(t *testing.T) {
	// Arrange
	ctx := context.Background()
	dir, outside := t.TempDir(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret"), []byte("private"), 0o600))
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "link")))
	storage := service.New(dir)
	// Act & Assert
	require.Error(t, storage.Save(ctx, "link/new", []byte("data")))
	_, err := storage.Read(ctx, "link/secret")
	require.Error(t, err)
	require.Error(t, storage.Delete(ctx, "link/secret"))
	data, err := os.ReadFile(filepath.Join(outside, "secret"))
	require.NoError(t, err)
	require.Equal(t, "private", string(data))
}

func TestStorageCannotOverwriteAnExistingObject(t *testing.T) {
	// Arrange
	ctx := context.Background()
	storage := service.New(t.TempDir())
	require.NoError(t, storage.Save(ctx, "file", []byte("original")))
	// Act
	err := storage.Save(ctx, "file", []byte("replacement"))
	// Assert
	require.ErrorIs(t, err, os.ErrExist)
	data, err := storage.Read(ctx, "file")
	require.NoError(t, err)
	require.Equal(t, "original", string(data))
}

func TestStorageSaveReturnsDirectoryError(t *testing.T) {
	// Arrange
	filename := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(filename, []byte("existing"), 0o600))
	storage := service.New(filepath.Join(filename, "uploads"))
	// Act & Assert
	require.Error(t, storage.Save(context.Background(), "new", []byte("data")))
}
