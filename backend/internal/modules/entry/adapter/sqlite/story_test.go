package sqlite_test

import (
	"context"
	"testing"
	"time"

	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestStoryEntriesUsePublicationTimeOrRecordedTimeAtWindowBoundary(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	src := sourcefix.New(t, pool).Push("News")
	repo := entrysqlite.NewRepository(pool)
	cutoff := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	old := cutoff.Add(-time.Nanosecond)
	add := func(title string, published *time.Time, recorded time.Time) {
		e, err := domain.NewEntry(src.ID, domain.EntryMetadata{Title: title, PublishedAt: published})
		require.NoError(t, err)
		e.CreatedAt = recorded
		e.UpdatedAt = recorded
		_, err = repo.CreateEntry(ctx, e)
		require.NoError(t, err)
	}
	add("boundary", &cutoff, old)
	add("fallback", nil, cutoff)
	add("expired publication", &old, cutoff)
	add("expired fallback", nil, old)
	// Act
	rows, err := repo.StoryEntries(ctx, cutoff)
	// Assert
	require.NoError(t, err)
	require.Len(t, rows, 2)
	var published, fallback int
	for _, row := range rows {
		if row.PublishedAt == nil {
			fallback++
		} else {
			require.Equal(t, cutoff, *row.PublishedAt)
			published++
		}
	}
	require.Equal(t, 1, published)
	require.Equal(t, 1, fallback)
}
