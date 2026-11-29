package sqlite_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	storysqlite "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestConcurrentAcknowledgmentsPreserveFurthestBoundary(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	source := sourcefix.New(t, pool).Push("News")
	repo := storysqlite.NewRepository(pool)
	var wg sync.WaitGroup
	errors := make(chan error, 10)
	// Act
	for i := int64(1); i <= 10; i++ {
		wg.Add(1)
		go func(n int64) { defer wg.Done(); errors <- repo.Acknowledge(ctx, source.ID, n) }(i)
	}
	wg.Wait()
	close(errors)
	// Assert
	for err := range errors {
		require.NoError(t, err)
	}
	seen, err := repo.Get(ctx, source.ID)
	require.NoError(t, err)
	require.Equal(t, int64(10), seen)
	_, err = repo.Get(ctx, uuid.New())
	require.NoError(t, err)
}
