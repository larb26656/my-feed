package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

// Embed the port so unexpected calls fail immediately. Only the upsert seam is
// implemented: these tests specify failures that HTTP/SQLite cannot force reliably.
type upsertRepo struct {
	repository.Repository
	lookup           func() (*domain.Entry, error)
	create           func(*domain.Entry) (*domain.Entry, error)
	createActivePush func(*domain.Entry) (*domain.Entry, error)
	update           func(*domain.Entry) (*domain.Entry, error)
}

func (r upsertRepo) GetEntryByLink(context.Context, string) (*domain.Entry, error) {
	return r.lookup()
}

func (r upsertRepo) CreateEntry(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
	return r.create(e)
}

func (r upsertRepo) CreateEntryForActivePush(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
	if r.createActivePush != nil {
		return r.createActivePush(e)
	}
	return r.create(e)
}

func (r upsertRepo) UpdateEntry(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
	return r.update(e)
}

type rssLookup struct {
	sourceapi.EntryReader
	id uuid.UUID
}

func (s rssLookup) Get(context.Context, uuid.UUID) (*sourceapi.SourceRef, error) {
	return &sourceapi.SourceRef{ID: s.id, Type: sourceapi.SourceTypeRSS, Active: true}, nil
}

type pushLookup struct {
	sourceapi.EntryReader
	id     uuid.UUID
	active bool
	gets   int
	flipAt int // after this many Get calls, Active becomes false when flipAt > 0
}

func (s *pushLookup) Get(context.Context, uuid.UUID) (*sourceapi.SourceRef, error) {
	s.gets++
	active := s.active
	if s.flipAt > 0 && s.gets >= s.flipAt {
		active = false
	}
	return &sourceapi.SourceRef{ID: s.id, Type: sourceapi.SourceTypePush, Active: active}, nil
}

func TestIngestionRecoversWhenAnotherWriterCreatesTheSameArticleFirst(t *testing.T) {
	// Arrange
	sourceID := uuid.New()
	winner, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "First writer", Link: "https://example.test/a"})
	require.NoError(t, err)
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	winner.MarkRead(at)
	winner.MarkSaved(at)
	lookups := 0
	repo := upsertRepo{
		lookup: func() (*domain.Entry, error) {
			lookups++
			if lookups == 1 {
				return nil, apperr.ResourceNotFound.New("entry not found")
			}
			return winner, nil
		},
		create: func(*domain.Entry) (*domain.Entry, error) {
			return nil, apperr.ResourceConflict.New("another writer won")
		},
		update: func(e *domain.Entry) (*domain.Entry, error) { require.Equal(t, winner.ID, e.ID); return e, nil },
	}

	// Act: ingest through the configured repository failure or conflict.
	result, err := service.New(repo, rssLookup{id: sourceID}).IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "Latest metadata", Link: winner.Link})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, 2, lookups)
	require.Equal(t, winner.ID, result.Entry.ID)
	require.Equal(t, "Latest metadata", result.Entry.Title)
	require.Equal(t, &at, result.Entry.ReadAt)
	require.Equal(t, &at, result.Entry.SavedAt)
}

func TestIngestionPropagatesStorageFailuresInsteadOfReportingSuccess(t *testing.T) {
	// Arrange
	storageFailure := errors.New("storage unavailable")
	for _, stage := range []string{"lookup", "create", "refresh", "lookup after conflict", "refresh after conflict"} {
		t.Run(stage, func(t *testing.T) {
			// Arrange: force a failure at this storage stage.
			sourceID := uuid.New()
			existing, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "Existing", Link: "https://example.test/a"})
			require.NoError(t, err)
			calls := 0
			repo := upsertRepo{
				lookup: func() (*domain.Entry, error) {
					calls++
					if stage == "lookup" || (stage == "lookup after conflict" && calls == 2) {
						return nil, storageFailure
					}
					if stage == "refresh" || calls == 2 {
						return existing, nil
					}
					return nil, apperr.ResourceNotFound.New("entry not found")
				},
				create: func(*domain.Entry) (*domain.Entry, error) {
					if stage == "create" {
						return nil, storageFailure
					}
					return nil, apperr.ResourceConflict.New("another writer won")
				},
				update: func(*domain.Entry) (*domain.Entry, error) { return nil, storageFailure },
			}

			// Act: ingest through the configured repository failure or conflict.
			result, err := service.New(repo, rssLookup{id: sourceID}).IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "Incoming", Link: existing.Link})

			// Assert
			require.ErrorIs(t, err, storageFailure)
			require.Nil(t, result)
		})
	}
}

func TestIngestLinklessEntriesAreCreatedIndependently(t *testing.T) {
	sourceID := uuid.New()
	repo := upsertRepo{create: func(e *domain.Entry) (*domain.Entry, error) { return e, nil }}
	svc := service.New(repo, rssLookup{id: sourceID})
	first, err := svc.IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "First", Link: "  "})
	require.NoError(t, err)
	second, err := svc.IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "Second"})
	require.NoError(t, err)
	require.True(t, first.Created)
	require.True(t, second.Created)
	require.NotEqual(t, first.Entry.ID, second.Entry.ID)
	require.Empty(t, first.Entry.Link)
}

func TestIngestionLeavesAnotherSourcesEntryUnchanged(t *testing.T) {
	owner, incoming := uuid.New(), uuid.New()
	existing, err := domain.NewEntry(owner, domain.EntryMetadata{Title: "Original", Link: "https://example.test/a"})
	require.NoError(t, err)
	repo := upsertRepo{lookup: func() (*domain.Entry, error) { return existing, nil }}
	result, err := service.New(repo, rssLookup{id: incoming}).IngestEntry(context.Background(), service.IngestEntryInput{SourceID: incoming, Title: "Different", Link: existing.Link})
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, owner, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
}

func TestIngestionRejectsMissingTitleEvenWhenAnotherSourceOwnsLink(t *testing.T) {
	owner, incoming := uuid.New(), uuid.New()
	existing, err := domain.NewEntry(owner, domain.EntryMetadata{Title: "Original", Link: "https://example.test/a"})
	require.NoError(t, err)
	repo := upsertRepo{lookup: func() (*domain.Entry, error) { return existing, nil }}
	_, err = service.New(repo, rssLookup{id: incoming}).IngestEntry(context.Background(), service.IngestEntryInput{SourceID: incoming, Title: "  ", Link: existing.Link})
	require.Error(t, err)
}

type balancedRepo struct {
	repository.Repository
	err error
}

func (r balancedRepo) ListBalanced(context.Context, time.Time, *repository.BalancedFeedCursor, int) ([]repository.BalancedRow, error) {
	return nil, r.err
}

func TestPushSubmitRecoversConflictWithoutRefreshingMetadata(t *testing.T) {
	// Arrange
	sourceID := uuid.New()
	winner, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "First writer", Link: "https://example.test/a"})
	require.NoError(t, err)
	lookups := 0
	updates := 0
	repo := upsertRepo{
		lookup: func() (*domain.Entry, error) {
			lookups++
			if lookups == 1 {
				return nil, apperr.ResourceNotFound.New("entry not found")
			}
			return winner, nil
		},
		createActivePush: func(*domain.Entry) (*domain.Entry, error) {
			return nil, apperr.ResourceConflict.New("another writer won")
		},
		update: func(e *domain.Entry) (*domain.Entry, error) {
			updates++
			return e, nil
		},
	}

	// Act
	result, err := service.New(repo, &pushLookup{id: sourceID, active: true}).SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Later title", Link: winner.Link, Description: "Later",
	})

	// Assert
	require.NoError(t, err)
	require.Equal(t, service.SubmitOutcomeAlreadyExists, result.Outcome)
	require.Equal(t, winner.ID, result.Entry.ID)
	require.Equal(t, "First writer", result.Entry.Title)
	require.Equal(t, 0, updates)
}

func TestPushSubmitRejectsWhenDestinationDeactivatesBeforeCreate(t *testing.T) {
	// Arrange
	sourceID := uuid.New()
	creates := 0
	repo := upsertRepo{
		lookup: func() (*domain.Entry, error) {
			return nil, apperr.ResourceNotFound.New("entry not found")
		},
		createActivePush: func(*domain.Entry) (*domain.Entry, error) {
			creates++
			return nil, domain.ErrSourceDeactivated.New("cannot submit to a deactivated Push Source")
		},
	}
	sources := &pushLookup{id: sourceID, active: false}

	// Act
	_, err := service.New(repo, sources).SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Too late", Link: "https://example.test/race",
	})

	// Assert: rejected on the initial active-push check; create never runs.
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrSourceDeactivated.Code, appErr.Code)
	require.Equal(t, 0, creates)
}

func TestPushSubmitRejectsWhenAtomicCreateSeesInactiveDestination(t *testing.T) {
	// Arrange: lookup still active, but the atomic create refuses the write.
	sourceID := uuid.New()
	creates := 0
	repo := upsertRepo{
		lookup: func() (*domain.Entry, error) {
			return nil, apperr.ResourceNotFound.New("entry not found")
		},
		createActivePush: func(*domain.Entry) (*domain.Entry, error) {
			creates++
			return nil, domain.ErrSourceDeactivated.New("cannot submit to a deactivated Push Source")
		},
	}
	sources := &pushLookup{id: sourceID, active: true, flipAt: 2}

	// Act
	_, err := service.New(repo, sources).SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Too late", Link: "https://example.test/race-atomic",
	})

	// Assert: create attempted once; re-check surfaces deactivated.
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrSourceDeactivated.Code, appErr.Code)
	require.Equal(t, 1, creates)
}

func TestListBalancedValidatesPageSizeAndWrapsRepositoryErrors(t *testing.T) {
	failure := errors.New("storage unavailable")
	svc := service.New(balancedRepo{err: failure}, nil)
	for _, size := range []int{-1, 0, 101} {
		_, err := svc.ListFeed(context.Background(), service.ListFeedInput{Mode: "balanced", PageSize: size})
		var appErr *apperr.AppError
		require.ErrorAs(t, err, &appErr)
		require.Equal(t, apperr.InvalidInput.Kind, appErr.Kind)
	}
	_, err := svc.ListFeed(context.Background(), service.ListFeedInput{Mode: "balanced", PageSize: 20})
	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "list balanced feed")
}
