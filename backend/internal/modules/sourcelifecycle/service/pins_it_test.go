//go:build integration
// +build integration

package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	lifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestFailedDeactivationPreservesPinsAndTheirRevision(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	src := sourcefix.New(t, pool).RSS("News", "https://example.test/pin-rollback")
	sources := sourcesvc.New(sqlite.NewRepository(pool), pool)
	before, err := sources.PinSource(ctx, src.ID)
	require.NoError(t, err)
	failure := errors.New("fetch lifecycle failed")
	service := lifecycle.New(pool, sources, failingFetchLifecycle{err: failure})
	// Act
	_, err = service.DeactivateSource(ctx, src.ID)
	after, readErr := sources.GetPins(ctx)
	// Assert
	require.ErrorIs(t, err, failure)
	require.NoError(t, readErr)
	require.Equal(t, before, after)
}
