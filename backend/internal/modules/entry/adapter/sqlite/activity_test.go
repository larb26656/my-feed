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

func TestListRecentActivityUsePublicationTimeOrRecordedTimeAtWindowBoundary(t *testing.T) {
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
	rows, err := repo.ListRecentActivity(ctx, cutoff)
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

func TestSnapshotBoundaryExcludesLaterEntryWithSameRecordedTime(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	src := sourcefix.New(t, pool).Push("News")
	repo := entrysqlite.NewRepository(pool)
	recorded := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	add := func(title string) {
		e, err := domain.NewEntry(src.ID, domain.EntryMetadata{Title: title})
		require.NoError(t, err)
		e.CreatedAt, e.UpdatedAt = recorded, recorded
		_, err = repo.CreateEntry(ctx, e)
		require.NoError(t, err)
	}
	add("First")
	boundary, err := repo.SnapshotBoundary(ctx, src.ID)
	require.NoError(t, err)
	add("Later")
	// Act
	rows, err := repo.ListRecentActivity(ctx, recorded)
	// Assert
	require.NoError(t, err)
	require.Len(t, rows, 2)
	var after int
	for _, row := range rows {
		if row.Sequence > boundary {
			after++
		}
	}
	require.Equal(t, 1, after)
}

func TestDeletingEntryPreservesIssuedSnapshotBoundary(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	src := sourcefix.New(t, pool).Push("News")
	repo := entrysqlite.NewRepository(pool)
	entry, err := domain.NewEntry(src.ID, domain.EntryMetadata{Title: "Latest"})
	require.NoError(t, err)
	_, err = repo.CreateEntry(ctx, entry)
	require.NoError(t, err)
	boundary, err := repo.SnapshotBoundary(ctx, src.ID)
	require.NoError(t, err)
	require.Positive(t, boundary)
	// Act
	require.NoError(t, repo.DeleteEntry(ctx, entry.ID))
	// Assert
	after, err := repo.SnapshotBoundary(ctx, src.ID)
	require.NoError(t, err)
	require.Equal(t, boundary, after)
	var count int
	require.NoError(t, pool.QueryRowContext(ctx, `SELECT COUNT(*) FROM entry_record_sequence WHERE entry_id = ?`, entry.ID.String()).Scan(&count))
	require.Zero(t, count)
}
