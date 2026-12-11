package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	entryrepomocks "github.com/larb26656/my-feed/backend/internal/modules/entry/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourceapimocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

func TestBookmarkLinkCreatesASavedEntryFromFetchedMetadata(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	published := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	thumbnail := "https://cdn.example.test/cover.png"
	pages := &pageStub{meta: service.PageMetadata{
		Title:       "Fetched headline",
		Description: "Fetched summary",
		Thumbnail:   &thumbnail,
		PublishedAt: &published,
		Resolved:    true,
	}}
	link := "https://example.test/article"
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, manualID, e.SourceID)
		require.Equal(t, "Fetched headline", e.Title)
		require.Equal(t, link, e.Link)
		require.Equal(t, "Fetched summary", e.Description)
		require.Equal(t, thumbnail, *e.Thumbnail)
		require.Equal(t, published, *e.PublishedAt)
		require.NotNil(t, e.SavedAt)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: "  " + link + "  "})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, link, pages.link)
	require.Equal(t, 1, pages.calls)
	require.NotNil(t, result.Entry.SavedAt)
	require.Equal(t, "Fetched headline", result.Entry.Title)
}

func TestBookmarkLinkUsesTheLinkAsTitleWhenFetchingFails(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/down"
	pages := &pageStub{err: errors.New("timeout")}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, link, e.Title)
		require.Empty(t, e.Description)
		require.Nil(t, e.Thumbnail)
		require.Nil(t, e.PublishedAt)
		require.NotNil(t, e.SavedAt)
		require.Equal(t, manualID, e.SourceID)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, link, result.Entry.Title)
	require.NotNil(t, result.Entry.SavedAt)
}

func TestBookmarkLinkRefreshesAnEntryAlreadyOnSavedLinks(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/article"
	existing, err := domain.NewEntry(manualID, domain.EntryMetadata{Title: "Original", Link: link, Description: "Old", Body: "Keep body"})
	require.NoError(t, err)
	readAt := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	existing.MarkRead(readAt)
	thumbnail := "https://cdn.example.test/new.png"
	pages := &pageStub{meta: service.PageMetadata{Title: "Refreshed", Description: "New summary", Thumbnail: &thumbnail, Resolved: true}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
	repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, existing.ID, result.Entry.ID)
	require.Equal(t, manualID, result.Entry.SourceID)
	require.Equal(t, "Refreshed", result.Entry.Title)
	require.Equal(t, "New summary", result.Entry.Description)
	require.Equal(t, thumbnail, *result.Entry.Thumbnail)
	require.Equal(t, "Keep body", result.Entry.Body)
	require.Equal(t, readAt, *result.Entry.ReadAt)
	require.NotNil(t, result.Entry.SavedAt)
}

func TestBookmarkLinkKeepsSavedLinksMetadataWhenTheRefetchFails(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/article"
	existing, err := domain.NewEntry(manualID, domain.EntryMetadata{Title: "Original", Link: link, Description: "Keep me"})
	require.NoError(t, err)
	pages := &pageStub{err: errors.New("timeout")}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
	repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, "Original", result.Entry.Title)
	require.Equal(t, "Keep me", result.Entry.Description)
	require.NotNil(t, result.Entry.SavedAt)
}

func TestBookmarkLinkMarksAnotherSourcesEntrySavedWithoutFetching(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID, ownerID := uuid.New(), uuid.New()
	link := "https://example.test/shared"
	existing, err := domain.NewEntry(ownerID, domain.EntryMetadata{Title: "Original", Link: link, Description: "From the feed"})
	require.NoError(t, err)
	pages := &pageStub{err: errors.New("should not fetch")}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
	repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, ownerID, e.SourceID)
		require.Equal(t, "Original", e.Title)
		require.Equal(t, "From the feed", e.Description)
		require.NotNil(t, e.SavedAt)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, ownerID, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
	require.NotNil(t, result.Entry.SavedAt)
	require.Zero(t, pages.calls)
}

func TestBookmarkLinkRejectsANonHTTPLink(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	pages := &pageStub{err: errors.New("should not fetch")}
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: "ftp://example.com/a"})

	// Assert
	require.Nil(t, result)
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "VALIDATION", appErr.Code)
	require.Contains(t, appErr.Message, "http or https")
	require.Zero(t, pages.calls)
}

func TestBookmarkLinkMarksTheWinningEntrySavedWhenCreateLosesTheRace(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID, ownerID := uuid.New(), uuid.New()
	link := "https://example.test/race"
	winner, err := domain.NewEntry(ownerID, domain.EntryMetadata{Title: "Original", Link: link, Description: "Owned elsewhere"})
	require.NoError(t, err)
	pages := &pageStub{meta: service.PageMetadata{Title: "Fetched too late", Description: "Do not apply", Resolved: true}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	gomock.InOrder(
		repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found")),
		repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).Return(nil, apperr.ResourceConflict.New("another writer won")),
		repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(winner, nil),
		repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
			return e, nil
		}),
	)
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, ownerID, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
	require.Equal(t, "Owned elsewhere", result.Entry.Description)
	require.NotNil(t, result.Entry.SavedAt)
	require.Equal(t, 1, pages.calls)
}

func manualSource(id uuid.UUID) *sourceapi.SourceRef {
	return &sourceapi.SourceRef{ID: id, Type: sourceapi.SourceTypeManual, Active: true, Name: "Saved links"}
}

type pageStub struct {
	meta  service.PageMetadata
	err   error
	link  string
	calls int
}

func (p *pageStub) Fetch(_ context.Context, link string) (service.PageMetadata, error) {
	p.calls++
	p.link = link
	if p.err != nil {
		return service.PageMetadata{}, p.err
	}
	return p.meta, nil
}
