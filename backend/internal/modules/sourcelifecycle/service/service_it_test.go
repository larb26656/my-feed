//go:build integration
// +build integration

package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrydomain "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	fetchdomain "github.com/larb26656/my-feed/backend/internal/modules/fetch/domain"
	fetchsvc "github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	filestorage "github.com/larb26656/my-feed/backend/internal/modules/file/service"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcedomain "github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	"github.com/larb26656/my-feed/backend/internal/testkit"
)

type failingEntryDeletion struct {
	err error
}

func (f failingEntryDeletion) DeleteForSource(context.Context, uuid.UUID) error {
	return f.err
}

type failingFetchLifecycle struct {
	*fetchsvc.Service
	err error
}

func (f failingFetchLifecycle) HandleSourceDeactivated(context.Context, uuid.UUID) error {
	return f.err
}

func TestDeactivateSourceRollsBackAcrossModules(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sourceRepo := sourcesqlite.NewRepository(pool)
	fetchRepo := fetchsqlite.NewRepository(pool)

	source, err := sourcedomain.NewRSSSource("News", "https://example.test/rollback-deactivate")
	require.NoError(t, err)
	require.NoError(t, sourceRepo.CreateSource(ctx, source))
	job, err := fetchdomain.NewFetchJob(source.ID)
	require.NoError(t, err)
	require.NoError(t, fetchRepo.CreateFetchJob(ctx, job))

	failure := errors.New("injected fetch failure")
	api := sourcelifecycle.New(
		pool,
		sourcesvc.New(sourceRepo),
		failingFetchLifecycle{Service: fetchsvc.New(fetchRepo, nil, nil, nil, nil, fetchsvc.DefaultRetryBackoff, fetchsvc.DefaultScheduleInterval), err: failure},
	)

	_, err = api.DeactivateSource(ctx, source.ID)
	require.ErrorIs(t, err, failure)

	gotSource, err := sourceRepo.GetSourceByID(ctx, source.ID)
	require.NoError(t, err)
	require.True(t, gotSource.Active)

	gotJob, err := fetchRepo.GetFetchJobByID(ctx, job.ID)
	require.NoError(t, err)
	require.Equal(t, fetchdomain.StatusPending, gotJob.Status)
}

func TestDeleteSourceCommitsAcrossModules(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sourceRepo := sourcesqlite.NewRepository(pool)
	entryRepo := entrysqlite.NewRepository(pool)
	fetchRepo := fetchsqlite.NewRepository(pool)

	source, err := sourcedomain.NewRSSSource("News", "https://example.test/delete-commit")
	require.NoError(t, err)
	require.NoError(t, sourceRepo.CreateSource(ctx, source))
	entry, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "One", Link: "https://example.test/one"})
	require.NoError(t, err)
	_, err = entryRepo.CreateEntry(ctx, entry)
	require.NoError(t, err)
	job, err := fetchdomain.NewFetchJob(source.ID)
	require.NoError(t, err)
	require.NoError(t, fetchRepo.CreateFetchJob(ctx, job))

	del := sourcelifecycle.NewDeletion(
		pool,
		sourcesvc.New(sourceRepo),
		entrysvc.New(entryRepo, sourcesvc.New(sourceRepo), pool, "test-watermark-key"),
		fetchsvc.New(fetchRepo, nil, nil, nil, nil, fetchsvc.DefaultRetryBackoff, fetchsvc.DefaultScheduleInterval),
	)
	require.NoError(t, del.DeleteSource(ctx, source.ID))

	_, err = sourceRepo.GetSourceByID(ctx, source.ID)
	require.Error(t, err)
	_, err = entryRepo.GetEntryByID(ctx, entry.ID)
	require.Error(t, err)
	_, err = fetchRepo.GetFetchJobByID(ctx, job.ID)
	require.Error(t, err)
}

func TestDeleteSourceRollsBackWhenLaterModuleFails(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sourceRepo := sourcesqlite.NewRepository(pool)
	entryRepo := entrysqlite.NewRepository(pool)
	fetchRepo := fetchsqlite.NewRepository(pool)

	source, err := sourcedomain.NewRSSSource("News", "https://example.test/delete-rollback")
	require.NoError(t, err)
	require.NoError(t, sourceRepo.CreateSource(ctx, source))
	entry, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "One", Link: "https://example.test/rollback-one"})
	require.NoError(t, err)
	_, err = entryRepo.CreateEntry(ctx, entry)
	require.NoError(t, err)
	job, err := fetchdomain.NewFetchJob(source.ID)
	require.NoError(t, err)
	require.NoError(t, fetchRepo.CreateFetchJob(ctx, job))

	failure := errors.New("injected entry delete failure")
	del := sourcelifecycle.NewDeletion(
		pool,
		sourcesvc.New(sourceRepo),
		failingEntryDeletion{err: failure},
		fetchsvc.New(fetchRepo, nil, nil, nil, nil, fetchsvc.DefaultRetryBackoff, fetchsvc.DefaultScheduleInterval),
	)
	require.ErrorIs(t, del.DeleteSource(ctx, source.ID), failure)

	gotSource, err := sourceRepo.GetSourceByID(ctx, source.ID)
	require.NoError(t, err)
	require.Equal(t, source.ID, gotSource.ID)
	gotEntry, err := entryRepo.GetEntryByID(ctx, entry.ID)
	require.NoError(t, err)
	require.Equal(t, entry.ID, gotEntry.ID)
	gotJob, err := fetchRepo.GetFetchJobByID(ctx, job.ID)
	require.NoError(t, err)
	require.Equal(t, job.ID, gotJob.ID)
}

func TestDeleteSourceRunsProfileImageCleanupAfterCommit(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	dir := t.TempDir()
	storage := filestorage.New(dir)
	imageID := uuid.NewString()
	require.NoError(t, os.WriteFile(filepath.Join(dir, imageID), []byte("img"), 0o600))

	sourceRepo := sourcesqlite.NewRepository(pool)
	source, err := sourcedomain.NewRSSSource("News", "https://example.test/image-cleanup")
	require.NoError(t, err)
	require.NoError(t, sourceRepo.CreateSource(ctx, source))
	require.NoError(t, sourceRepo.SetProfileImage(ctx, source.ID, imageID))

	sourceService := sourcesvc.New(sourceRepo)
	sourceService.SetFileStorage(storage)
	del := sourcelifecycle.NewDeletion(
		pool,
		sourceService,
		entrysvc.New(entrysqlite.NewRepository(pool), sourceService, pool, "test-watermark-key"),
		fetchsvc.New(fetchsqlite.NewRepository(pool), nil, nil, nil, nil, fetchsvc.DefaultRetryBackoff, fetchsvc.DefaultScheduleInterval),
	)
	require.NoError(t, del.DeleteSource(ctx, source.ID))
	_, err = os.Stat(filepath.Join(dir, imageID))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestDeleteSourceSkipsCleanupWhenTransactionRollsBack(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	dir := t.TempDir()
	storage := filestorage.New(dir)
	imageID := uuid.NewString()
	require.NoError(t, os.WriteFile(filepath.Join(dir, imageID), []byte("img"), 0o600))

	sourceRepo := sourcesqlite.NewRepository(pool)
	source, err := sourcedomain.NewRSSSource("News", "https://example.test/image-rollback")
	require.NoError(t, err)
	require.NoError(t, sourceRepo.CreateSource(ctx, source))
	require.NoError(t, sourceRepo.SetProfileImage(ctx, source.ID, imageID))

	sourceService := sourcesvc.New(sourceRepo)
	sourceService.SetFileStorage(storage)
	failure := errors.New("injected entry delete failure")
	del := sourcelifecycle.NewDeletion(
		pool,
		sourceService,
		failingEntryDeletion{err: failure},
		fetchsvc.New(fetchsqlite.NewRepository(pool), nil, nil, nil, nil, fetchsvc.DefaultRetryBackoff, fetchsvc.DefaultScheduleInterval),
	)
	require.ErrorIs(t, del.DeleteSource(ctx, source.ID), failure)
	_, err = os.Stat(filepath.Join(dir, imageID))
	require.NoError(t, err)
}
