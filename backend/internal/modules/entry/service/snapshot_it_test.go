//go:build integration
// +build integration

package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type snapshotRepository struct {
	repository.Repository
	afterBoundary func()
}

func (r snapshotRepository) SnapshotBoundary(ctx context.Context, id uuid.UUID) (int64, error) {
	boundary, err := r.Repository.SnapshotBoundary(ctx, id)
	if err == nil {
		r.afterBoundary()
	}
	return boundary, err
}

func TestSourceFeedPageAndWatermarkUseOneSnapshotDuringAnInsert(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "snapshot.db")
	reader, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	testkit.Migrate(t, reader.DB)
	writer, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, writer.Close()) })
	_, err = writer.ExecContext(ctx, "PRAGMA busy_timeout = 0")
	require.NoError(t, err)

	source := sourcefix.New(t, reader).Push("News")
	recorded := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	newEntry := func(title string) *domain.Entry {
		entry, err := domain.NewEntry(source.ID, domain.EntryMetadata{Title: title})
		require.NoError(t, err)
		entry.CreatedAt, entry.UpdatedAt = recorded, recorded
		return entry
	}
	first, later := newEntry("First"), newEntry("Later")
	readerRepo, writerRepo := entrysqlite.NewRepository(reader), entrysqlite.NewRepository(writer)
	_, err = writerRepo.CreateEntry(ctx, first)
	require.NoError(t, err)
	var insertErr error
	wrapped := snapshotRepository{Repository: readerRepo, afterBoundary: func() {
		_, insertErr = writerRepo.CreateEntry(ctx, later)
	}}
	svc := service.New(wrapped, nil, reader, "test-watermark-key")

	// Act
	page, err := svc.ListEntries(ctx, service.ListEntriesInput{
		Criteria: repository.EntryListCriteria{SourceID: &source.ID},
	})

	// Assert
	require.NoError(t, err)
	require.Len(t, page.Entries, 1)
	require.Equal(t, first.ID, page.Entries[0].ID)
	var busy *sqlite.Error
	require.True(t, errors.As(insertErr, &busy), "expected SQLite to block the interleaved write, got %v", insertErr)
	require.Equal(t, sqlite3.SQLITE_BUSY, busy.Code())

	_, err = writerRepo.CreateEntry(ctx, later)
	require.NoError(t, err)
	validator := service.New(readerRepo, nil, reader, "test-watermark-key")
	boundary, err := validator.ValidateWatermark(ctx, source.ID, page.Watermark)
	require.NoError(t, err)
	stories, err := validator.ListRecentActivity(ctx, recorded)
	require.NoError(t, err)
	require.Len(t, stories, 2)
	unseen := 0
	for _, entry := range stories {
		if entry.Sequence > boundary {
			unseen++
		}
	}
	require.Equal(t, 1, unseen)
}
