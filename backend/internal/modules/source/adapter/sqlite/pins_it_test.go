//go:build integration
// +build integration

package sqlite_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestSavingPinsRejectsAnOutdatedRevisionWithoutChangingOrder(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	fix := sourcefix.New(t, pool)
	first := fix.RSS("First", "https://example.test/persist-first")
	second := fix.RSS("Second", "https://example.test/persist-second")
	repo := sqlite.NewRepository(pool)
	ctx := context.Background()
	require.NoError(t, pool.WithinTransaction(ctx, func(ctx context.Context) error { return repo.SavePins(ctx, []uuid.UUID{first.ID}, 1) }))
	// Act
	err := pool.WithinTransaction(ctx, func(ctx context.Context) error { return repo.SavePins(ctx, []uuid.UUID{second.ID}, 1) })
	ids, revision, readErr := repo.GetPins(ctx)
	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "SOURCE_PINS_STALE", failure.Code)
	require.NoError(t, readErr)
	require.Equal(t, []uuid.UUID{first.ID}, ids)
	require.EqualValues(t, 1, revision)
}

func TestPinnedSourceOrderAndRevisionSurviveReopening(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pins.db")
	pool, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	testkit.Migrate(t, pool.DB)
	fix := sourcefix.New(t, pool)
	first := fix.RSS("First", "https://example.test/reopen-first")
	second := fix.RSS("Second", "https://example.test/reopen-second")
	repo := sqlite.NewRepository(pool)
	require.NoError(t, pool.WithinTransaction(ctx, func(ctx context.Context) error { return repo.SavePins(ctx, []uuid.UUID{second.ID, first.ID}, 1) }))
	require.NoError(t, pool.Close())
	// Act
	reopened, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	defer reopened.Close()
	ids, revision, err := sqlite.NewRepository(reopened).GetPins(ctx)
	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{second.ID, first.ID}, ids)
	require.EqualValues(t, 1, revision)
}

func TestPinStorageLimitRollsBackTheCollectionAndRevision(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	fix := sourcefix.New(t, pool)
	repo := sqlite.NewRepository(pool)
	ids := make([]uuid.UUID, 11)
	for i := range ids {
		ids[i] = fix.RSS(fmt.Sprintf("Source %d", i), fmt.Sprintf("https://example.test/storage-limit-%d", i)).ID
	}
	ctx := context.Background()
	// Act
	err := pool.WithinTransaction(ctx, func(ctx context.Context) error { return repo.SavePins(ctx, ids, 1) })
	stored, revision, readErr := repo.GetPins(ctx)
	// Assert
	require.Error(t, err)
	require.NoError(t, readErr)
	require.Empty(t, stored)
	require.Zero(t, revision)
}
