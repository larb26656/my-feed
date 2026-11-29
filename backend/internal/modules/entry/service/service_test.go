package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	entryrepomocks "github.com/larb26656/my-feed/backend/internal/modules/entry/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourceapimocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func rssSource(id uuid.UUID) *sourceapi.SourceRef {
	return &sourceapi.SourceRef{ID: id, Type: sourceapi.SourceTypeRSS, Active: true}
}

func pushSource(id uuid.UUID, active bool) *sourceapi.SourceRef {
	return &sourceapi.SourceRef{ID: id, Type: sourceapi.SourceTypePush, Active: active}
}

func TestIngestionRecoversWhenAnotherWriterCreatesTheSameArticleFirst(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)

	sourceID := uuid.New()
	winner, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "First writer", Link: "https://example.test/a"})
	require.NoError(t, err)
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	winner.MarkRead(at)
	winner.MarkSaved(at)

	sources.EXPECT().Get(gomock.Any(), sourceID).Return(rssSource(sourceID), nil)
	gomock.InOrder(
		repo.EXPECT().GetEntryByLink(gomock.Any(), winner.Link).Return(nil, apperr.ResourceNotFound.New("entry not found")),
		repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).Return(nil, apperr.ResourceConflict.New("another writer won")),
		repo.EXPECT().GetEntryByLink(gomock.Any(), winner.Link).Return(winner, nil),
		repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
			require.Equal(t, winner.ID, e.ID)
			return e, nil
		}),
	)

	// Act
	result, err := service.New(repo, sources, nil, "").IngestEntry(context.Background(), service.IngestEntryInput{
		SourceID: sourceID, Title: "Latest metadata", Link: winner.Link,
	})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, winner.ID, result.Entry.ID)
	require.Equal(t, "Latest metadata", result.Entry.Title)
	require.Equal(t, &at, result.Entry.ReadAt)
	require.Equal(t, &at, result.Entry.SavedAt)
}

func TestIngestionPropagatesStorageFailuresInsteadOfReportingSuccess(t *testing.T) {
	storageFailure := errors.New("storage unavailable")
	cases := []struct {
		name  string
		setup func(repo *entryrepomocks.MockRepository, sourceID uuid.UUID, existing *domain.Entry)
	}{
		{
			name: "lookup",
			setup: func(repo *entryrepomocks.MockRepository, _ uuid.UUID, existing *domain.Entry) {
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(nil, storageFailure)
			},
		},
		{
			name: "create",
			setup: func(repo *entryrepomocks.MockRepository, _ uuid.UUID, existing *domain.Entry) {
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
				repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).Return(nil, storageFailure)
			},
		},
		{
			name: "refresh",
			setup: func(repo *entryrepomocks.MockRepository, _ uuid.UUID, existing *domain.Entry) {
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(existing, nil)
				repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).Return(nil, storageFailure)
			},
		},
		{
			name: "lookup after conflict",
			setup: func(repo *entryrepomocks.MockRepository, _ uuid.UUID, existing *domain.Entry) {
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
				repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).Return(nil, apperr.ResourceConflict.New("another writer won"))
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(nil, storageFailure)
			},
		},
		{
			name: "refresh after conflict",
			setup: func(repo *entryrepomocks.MockRepository, _ uuid.UUID, existing *domain.Entry) {
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
				repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).Return(nil, apperr.ResourceConflict.New("another writer won"))
				repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(existing, nil)
				repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).Return(nil, storageFailure)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange: force a failure at this storage stage.
			ctrl := gomock.NewController(t)
			repo := entryrepomocks.NewMockRepository(ctrl)
			sources := sourceapimocks.NewMockEntryReader(ctrl)

			sourceID := uuid.New()
			existing, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "Existing", Link: "https://example.test/a"})
			require.NoError(t, err)

			sources.EXPECT().Get(gomock.Any(), sourceID).Return(rssSource(sourceID), nil)
			tc.setup(repo, sourceID, existing)

			// Act
			result, err := service.New(repo, sources, nil, "").IngestEntry(context.Background(), service.IngestEntryInput{
				SourceID: sourceID, Title: "Incoming", Link: existing.Link,
			})

			// Assert
			require.ErrorIs(t, err, storageFailure)
			require.Nil(t, result)
		})
	}
}

func TestIngestLinklessEntriesAreCreatedIndependently(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	sourceID := uuid.New()

	sources.EXPECT().Get(gomock.Any(), sourceID).Return(rssSource(sourceID), nil).Times(2)
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		return e, nil
	}).Times(2)

	svc := service.New(repo, sources, nil, "")

	// Act
	first, err := svc.IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "First", Link: "  "})
	require.NoError(t, err)
	second, err := svc.IngestEntry(context.Background(), service.IngestEntryInput{SourceID: sourceID, Title: "Second"})
	require.NoError(t, err)

	// Assert
	require.True(t, first.Created)
	require.True(t, second.Created)
	require.NotEqual(t, first.Entry.ID, second.Entry.ID)
	require.Empty(t, first.Entry.Link)
}

func TestIngestionLeavesAnotherSourcesEntryUnchanged(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)

	owner, incoming := uuid.New(), uuid.New()
	existing, err := domain.NewEntry(owner, domain.EntryMetadata{Title: "Original", Link: "https://example.test/a"})
	require.NoError(t, err)

	sources.EXPECT().Get(gomock.Any(), incoming).Return(rssSource(incoming), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), existing.Link).Return(existing, nil)

	// Act
	result, err := service.New(repo, sources, nil, "").IngestEntry(context.Background(), service.IngestEntryInput{
		SourceID: incoming, Title: "Different", Link: existing.Link,
	})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, owner, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
}

func TestIngestionRejectsMissingTitleEvenWhenAnotherSourceOwnsLink(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)

	owner, incoming := uuid.New(), uuid.New()
	existing, err := domain.NewEntry(owner, domain.EntryMetadata{Title: "Original", Link: "https://example.test/a"})
	require.NoError(t, err)
	_ = existing

	sources.EXPECT().Get(gomock.Any(), incoming).Return(rssSource(incoming), nil)
	// Domain rejects empty title before any repository call.

	// Act
	_, err = service.New(repo, sources, nil, "").IngestEntry(context.Background(), service.IngestEntryInput{
		SourceID: incoming, Title: "  ", Link: existing.Link,
	})

	// Assert
	require.Error(t, err)
}

func TestPushSubmitRecoversConflictWithoutRefreshingMetadata(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)

	sourceID := uuid.New()
	winner, err := domain.NewEntry(sourceID, domain.EntryMetadata{Title: "First writer", Link: "https://example.test/a"})
	require.NoError(t, err)

	sources.EXPECT().Get(gomock.Any(), sourceID).Return(pushSource(sourceID, true), nil)
	gomock.InOrder(
		repo.EXPECT().GetEntryByLink(gomock.Any(), winner.Link).Return(nil, apperr.ResourceNotFound.New("entry not found")),
		repo.EXPECT().CreateEntryForActivePush(gomock.Any(), gomock.Any()).Return(nil, apperr.ResourceConflict.New("another writer won")),
		repo.EXPECT().GetEntryByLink(gomock.Any(), winner.Link).Return(winner, nil),
	)

	// Act
	result, err := service.New(repo, sources, nil, "").SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Later title", Link: winner.Link, Description: "Later",
	})

	// Assert
	require.NoError(t, err)
	require.Equal(t, service.SubmitOutcomeAlreadyExists, result.Outcome)
	require.Equal(t, winner.ID, result.Entry.ID)
	require.Equal(t, "First writer", result.Entry.Title)
}

func TestPushSubmitRejectsWhenDestinationDeactivatesBeforeCreate(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	sourceID := uuid.New()

	sources.EXPECT().Get(gomock.Any(), sourceID).Return(pushSource(sourceID, false), nil)
	// Rejected on the initial active-push check; create never runs.

	// Act
	_, err := service.New(repo, sources, nil, "").SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Too late", Link: "https://example.test/race",
	})

	// Assert
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrSourceDeactivated.Code, appErr.Code)
}

func TestPushSubmitRejectsWhenAtomicCreateSeesInactiveDestination(t *testing.T) {
	// Arrange: lookup still active, but the atomic create refuses the write.
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	sourceID := uuid.New()

	gomock.InOrder(
		sources.EXPECT().Get(gomock.Any(), sourceID).Return(pushSource(sourceID, true), nil),
		repo.EXPECT().GetEntryByLink(gomock.Any(), "https://example.test/race-atomic").Return(nil, apperr.ResourceNotFound.New("entry not found")),
		repo.EXPECT().CreateEntryForActivePush(gomock.Any(), gomock.Any()).Return(nil, domain.ErrSourceDeactivated.New("cannot submit to a deactivated Push Source")),
		sources.EXPECT().Get(gomock.Any(), sourceID).Return(pushSource(sourceID, false), nil),
	)

	// Act
	_, err := service.New(repo, sources, nil, "").SubmitToPushSource(context.Background(), service.SubmitToPushSourceInput{
		SourceID: sourceID, Title: "Too late", Link: "https://example.test/race-atomic",
	})

	// Assert: create attempted once; re-check surfaces deactivated.
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrSourceDeactivated.Code, appErr.Code)
}

func TestListBalancedValidatesPageSizeAndWrapsRepositoryErrors(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	failure := errors.New("storage unavailable")
	svc := service.New(repo, nil, nil, "")

	for _, size := range []int{-1, 0, 101} {
		_, err := svc.ListFeed(context.Background(), service.ListFeedInput{Mode: "balanced", PageSize: size})
		var appErr *apperr.AppError
		require.ErrorAs(t, err, &appErr)
		require.Equal(t, apperr.InvalidInput.Kind, appErr.Kind)
	}

	repo.EXPECT().ListBalanced(gomock.Any(), gomock.Any(), gomock.Nil(), 21).Return(nil, failure)

	// Act
	_, err := svc.ListFeed(context.Background(), service.ListFeedInput{Mode: "balanced", PageSize: 20})

	// Assert
	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "list balanced feed")
}
