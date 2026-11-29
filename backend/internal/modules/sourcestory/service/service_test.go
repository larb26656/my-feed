package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrydomain "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	storysqlite "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/sqlite"
	story "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestListUsesPublicationWindowAndOrdersByRecordedTime(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	fixture := sourcefix.New(t, pool)
	a := fixture.RSS("A", "https://example.test/a")
	b := fixture.Push("B")
	expired := fixture.RSS("Expired", "https://example.test/old")
	manual := fixture.ManualSavedLinks()
	now := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	repo := entrysqlite.NewRepository(pool)
	add := func(id uuid.UUID, published *time.Time, recorded time.Time) {
		e, err := entrydomain.NewEntry(id, entrydomain.EntryMetadata{Title: "Entry", PublishedAt: published})
		require.NoError(t, err)
		e.CreatedAt = recorded
		e.UpdatedAt = recorded
		_, err = repo.CreateEntry(ctx, e)
		require.NoError(t, err)
	}
	boundary := now.Add(-48 * time.Hour)
	tooOld := boundary.Add(-time.Nanosecond)
	add(a.ID, &boundary, now.Add(-time.Hour))
	add(a.ID, nil, now.Add(-3*time.Hour))
	add(b.ID, nil, now.Add(-2*time.Hour))
	add(expired.ID, &tooOld, now)
	add(manual.ID, nil, now)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool))
	svc := story.New(entrysvc.New(repo, sources), sources, storysqlite.NewRepository(pool))
	// Act
	result, err := svc.List(ctx, now)
	// Assert
	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Equal(t, a.ID, result[0].ID)
	require.Equal(t, b.ID, result[1].ID)
}

func TestArrivalWithSameRecordedTimeRemainsUnseenAfterSnapshot(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	src := sourcefix.New(t, pool).Push("News")
	repo := entrysqlite.NewRepository(pool)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool))
	entries := entrysvc.New(repo, sources, pool)
	svc := story.New(entries, sources, storysqlite.NewRepository(pool))
	recorded := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	add := func(title string) {
		e, err := entrydomain.NewEntry(src.ID, entrydomain.EntryMetadata{Title: title})
		require.NoError(t, err)
		e.CreatedAt = recorded
		e.UpdatedAt = recorded
		_, err = repo.CreateEntry(ctx, e)
		require.NoError(t, err)
	}
	add("First")
	page, err := entries.ListEntries(ctx, entrysvc.ListEntriesInput{Criteria: repository.EntryListCriteria{SourceID: &src.ID}})
	require.NoError(t, err)
	add("Later")
	// Act
	require.NoError(t, svc.Acknowledge(ctx, src.ID, page.Watermark))
	stories, err := svc.List(ctx, recorded)
	// Assert
	require.NoError(t, err)
	require.Len(t, stories, 1)
	require.Equal(t, src.ID, stories[0].ID)
}

func TestRejectsWatermarkIssuedForAnotherSource(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	fixture := sourcefix.New(t, pool)
	first, second := fixture.Push("First"), fixture.Push("Second")
	repo := entrysqlite.NewRepository(pool)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool))
	entries := entrysvc.New(repo, sources, pool)
	svc := story.New(entries, sources, storysqlite.NewRepository(pool))
	page, err := entries.ListEntries(ctx, entrysvc.ListEntriesInput{Criteria: repository.EntryListCriteria{SourceID: &first.ID}})
	require.NoError(t, err)
	// Act
	err = svc.Acknowledge(ctx, second.ID, page.Watermark)
	// Assert
	require.ErrorContains(t, err, "invalid Source watermark")
}
