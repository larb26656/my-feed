package service_test

import (
	"context"
	"errors"
	"strings"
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

func TestBookmarkLinkUsesACallerTitleAndKeepsTheFetchedDescription(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	thumbnail := "https://cdn.example.test/cover.png"
	published := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	link := "https://example.test/article"
	pages := &pageStub{meta: service.PageMetadata{
		Title: "Fetched headline", Description: "Fetched summary", Thumbnail: &thumbnail, PublishedAt: &published, Resolved: true,
	}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, "Caller title", e.Title)
		require.Equal(t, "Fetched summary", e.Description)
		require.Equal(t, thumbnail, *e.Thumbnail)
		require.Equal(t, published, *e.PublishedAt)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Title: "  Caller title  "})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, "Caller title", result.Entry.Title)
	require.Equal(t, "Fetched summary", result.Entry.Description)
	require.Equal(t, 1, pages.calls)
}

func TestBookmarkLinkUsesACallerDescriptionAndKeepsTheFetchedTitle(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/article"
	pages := &pageStub{meta: service.PageMetadata{Title: "Fetched headline", Description: "Fetched summary", Resolved: true}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, "Fetched headline", e.Title)
		require.Equal(t, "Caller summary", e.Description)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Description: " Caller summary "})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, "Fetched headline", result.Entry.Title)
	require.Equal(t, "Caller summary", result.Entry.Description)
}

func TestBookmarkLinkUsesCallerTitleAndDescriptionTogether(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	thumbnail := "https://cdn.example.test/cover.png"
	link := "https://example.test/article"
	pages := &pageStub{meta: service.PageMetadata{Title: "Fetched headline", Description: "Fetched summary", Thumbnail: &thumbnail, Resolved: true}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, "Caller title", e.Title)
		require.Equal(t, "Caller summary", e.Description)
		require.Equal(t, thumbnail, *e.Thumbnail)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		Link: link, Title: "Caller title", Description: "Caller summary",
	})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, "Caller title", result.Entry.Title)
	require.Equal(t, "Caller summary", result.Entry.Description)
	require.Equal(t, thumbnail, *result.Entry.Thumbnail)
}

func TestBookmarkLinkTreatsABlankOverrideAsOmitted(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/article"
	pages := &pageStub{meta: service.PageMetadata{Title: "Fetched headline", Description: "Fetched summary", Resolved: true}}
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(manualID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Title: "   ", Description: "  "})

	// Assert
	require.NoError(t, err)
	require.Equal(t, "Fetched headline", result.Entry.Title)
	require.Equal(t, "Fetched summary", result.Entry.Description)
}

func TestBookmarkLinkKeepsCallerTextWhenTheFetchFails(t *testing.T) {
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
		require.Equal(t, "Caller title", e.Title)
		require.Equal(t, "Caller summary", e.Description)
		require.Nil(t, e.Thumbnail)
		require.Nil(t, e.PublishedAt)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		Link: link, Title: "Caller title", Description: "Caller summary",
	})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, "Caller title", result.Entry.Title)
	require.Equal(t, "Caller summary", result.Entry.Description)
}

func TestBookmarkLinkUsesTheLinkAsTitleWhenOnlyTheDescriptionIsOverriddenAndTheFetchFails(t *testing.T) {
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
		require.Equal(t, "Caller summary", e.Description)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Description: "Caller summary"})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, link, result.Entry.Title)
	require.Equal(t, "Caller summary", result.Entry.Description)
}

func TestBookmarkLinkAppliesOverridesWhenRefreshingSavedLinksFailsToFetch(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	manualID := uuid.New()
	link := "https://example.test/article"
	thumbnail := "https://cdn.example.test/keep.png"
	published := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	existing, err := domain.NewEntry(manualID, domain.EntryMetadata{
		Title: "Original", Link: link, Description: "Keep me", Thumbnail: &thumbnail, PublishedAt: &published,
	})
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
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Title: "Caller title"})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, "Caller title", result.Entry.Title)
	require.Equal(t, "Keep me", result.Entry.Description)
	require.Equal(t, thumbnail, *result.Entry.Thumbnail)
	require.Equal(t, published, *result.Entry.PublishedAt)
	require.NotNil(t, result.Entry.SavedAt)
}

func TestBookmarkLinkIgnoresOverridesWhenAnotherSourceOwnsTheLink(t *testing.T) {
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
		require.Equal(t, "Original", e.Title)
		require.Equal(t, "From the feed", e.Description)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		Link: link, Title: "Caller title", Description: "Caller summary",
	})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, ownerID, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
	require.Equal(t, "From the feed", result.Entry.Description)
	require.Zero(t, pages.calls)
}

func TestBookmarkLinkRejectsOverridesOutsideTheEntryLimits(t *testing.T) {
	cases := []struct {
		name        string
		title       string
		description string
		message     string
	}{
		{name: "short title", title: "ab", message: "between 3 and 255"},
		{name: "long title", title: strings.Repeat("a", 256), message: "between 3 and 255"},
		{name: "long description", description: strings.Repeat("a", 1001), message: "at most 1000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			repo := entryrepomocks.NewMockRepository(ctrl)
			sources := sourceapimocks.NewMockEntryReader(ctrl)
			pages := &pageStub{err: errors.New("should not fetch")}
			svc := service.New(repo, sources, nil)
			svc.SetPageMetadata(pages)

			// Act
			result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
				Link: "https://example.test/a", Title: tc.title, Description: tc.description,
			})

			// Assert
			require.Nil(t, result)
			var appErr *apperr.AppError
			require.ErrorAs(t, err, &appErr)
			require.Equal(t, "VALIDATION", appErr.Code)
			require.Contains(t, appErr.Message, tc.message)
			require.Zero(t, pages.calls)
		})
	}
}

func TestBookmarkLinkRecordsANewEntryOnTheRequestedPushSource(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	pushID := uuid.New()
	link := "https://example.test/briefing"
	pages := &pageStub{meta: service.PageMetadata{Title: "Fetched headline", Description: "Fetched summary", Resolved: true}}
	sources.EXPECT().Get(gomock.Any(), pushID).Return(pushSource(pushID, true), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("entry not found"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, pushID, e.SourceID)
		require.Equal(t, "Caller title", e.Title)
		require.Equal(t, "Fetched summary", e.Description)
		require.NotNil(t, e.SavedAt)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		SourceID: pushID, Link: link, Title: "Caller title",
	})

	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, pushID, result.Entry.SourceID)
	require.Equal(t, "Caller title", result.Entry.Title)
	require.Equal(t, "Fetched summary", result.Entry.Description)
}

func TestBookmarkLinkRefreshesAnEntryAlreadyOnTheTargetPushSource(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	pushID := uuid.New()
	link := "https://example.test/briefing"
	existing, err := domain.NewEntry(pushID, domain.EntryMetadata{Title: "Original", Link: link, Description: "Old"})
	require.NoError(t, err)
	pages := &pageStub{err: errors.New("timeout")}
	sources.EXPECT().Get(gomock.Any(), pushID).Return(pushSource(pushID, true), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
	repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		SourceID: pushID, Link: link, Description: "Caller summary",
	})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, pushID, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
	require.Equal(t, "Caller summary", result.Entry.Description)
	require.NotNil(t, result.Entry.SavedAt)
}

func TestBookmarkLinkLeavesAnotherSourceUntouchedWhenAPushSourceIsRequested(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	pushID, ownerID := uuid.New(), uuid.New()
	link := "https://example.test/shared"
	existing, err := domain.NewEntry(ownerID, domain.EntryMetadata{Title: "Original", Link: link, Description: "From the feed"})
	require.NoError(t, err)
	pages := &pageStub{err: errors.New("should not fetch")}
	sources.EXPECT().Get(gomock.Any(), pushID).Return(pushSource(pushID, true), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
	repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
		require.Equal(t, ownerID, e.SourceID)
		require.Equal(t, "Original", e.Title)
		return e, nil
	})
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(pages)

	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
		SourceID: pushID, Link: link, Title: "Caller title",
	})

	// Assert
	require.NoError(t, err)
	require.False(t, result.Created)
	require.Equal(t, ownerID, result.Entry.SourceID)
	require.Equal(t, "Original", result.Entry.Title)
	require.NotNil(t, result.Entry.SavedAt)
	require.Zero(t, pages.calls)
}

func TestBookmarkLinkRejectsASourceThatCannotAcceptABookmark(t *testing.T) {
	pushID := uuid.New()
	missingID := uuid.New()
	cases := []struct {
		name    string
		id      uuid.UUID
		src     *sourceapi.SourceRef
		lookup  error
		code    string
		message string
	}{
		{name: "missing", id: missingID, lookup: apperr.ResourceNotFound.New("source not found"), code: "NOT_FOUND", message: "not found"},
		{name: "inactive push", id: pushID, src: pushSource(pushID, false), code: "SOURCE_DEACTIVATED", message: "deactivated"},
		{name: "rss", id: uuid.New(), src: &sourceapi.SourceRef{ID: uuid.New(), Type: sourceapi.SourceTypeRSS, Active: true}, code: "VALIDATION", message: "Push Source"},
		{name: "manual", id: uuid.New(), src: manualSource(uuid.New()), code: "VALIDATION", message: "Push Source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			repo := entryrepomocks.NewMockRepository(ctrl)
			sources := sourceapimocks.NewMockEntryReader(ctrl)
			pages := &pageStub{err: errors.New("should not fetch")}
			if tc.lookup != nil {
				sources.EXPECT().Get(gomock.Any(), tc.id).Return(nil, tc.lookup)
			} else {
				tc.src.ID = tc.id
				sources.EXPECT().Get(gomock.Any(), tc.id).Return(tc.src, nil)
			}
			svc := service.New(repo, sources, nil)
			svc.SetPageMetadata(pages)

			// Act
			result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{
				SourceID: tc.id, Link: "https://example.test/" + tc.name,
			})

			// Assert
			require.Nil(t, result)
			var appErr *apperr.AppError
			require.ErrorAs(t, err, &appErr)
			require.Equal(t, tc.code, appErr.Code)
			require.Contains(t, appErr.Message, tc.message)
			require.Zero(t, pages.calls)
		})
	}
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

func TestBookmarkLinkWithoutMarkSavedPreservesDuplicatesAndRaceWinners(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		race, sameSource, saved bool
	}{
		{"other unsaved", false, false, false},
		{"other saved", false, false, true},
		{"target unsaved", false, true, false},
		{"target saved", false, true, true},
		{"race other saved", true, false, true},
		{"race other unsaved", true, false, false},
		{"race target saved", true, true, true},
		{"race target unsaved", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			repo := entryrepomocks.NewMockRepository(ctrl)
			sources := sourceapimocks.NewMockEntryReader(ctrl)
			targetID, ownerID := uuid.New(), uuid.New()
			if tc.sameSource {
				ownerID = targetID
			}
			link := "https://example.test/duplicate"
			existing, err := domain.NewEntry(ownerID, domain.EntryMetadata{Title: "Original", Link: link, Description: "Original description"})
			require.NoError(t, err)
			savedAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
			if tc.saved {
				existing.MarkSaved(savedAt)
			}
			pages := &pageStub{meta: service.PageMetadata{Title: "Fetched", Resolved: true}}
			sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(targetID), nil)
			if tc.race {
				gomock.InOrder(repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("missing")),
					repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
						require.Nil(t, e.SavedAt)
						return nil, apperr.ResourceConflict.New("race")
					}),
					repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil))
			} else {
				repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(existing, nil)
			}
			if tc.sameSource {
				repo.EXPECT().UpdateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) { return e, nil })
			}
			svc := service.New(repo, sources, nil)
			svc.SetPageMetadata(pages)
			markSaved := false
			// Act
			result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, Title: "Override title", Description: "Override description", MarkSaved: &markSaved})
			// Assert
			require.NoError(t, err)
			require.False(t, result.Created)
			require.Equal(t, existing.ID, result.Entry.ID)
			if tc.saved {
				require.Equal(t, savedAt, *result.Entry.SavedAt)
			} else {
				require.Nil(t, result.Entry.SavedAt)
			}
			if tc.sameSource {
				require.Equal(t, "Override title", result.Entry.Title)
				require.Equal(t, "Override description", result.Entry.Description)
			} else {
				require.Equal(t, "Original", result.Entry.Title)
				require.Equal(t, "Original description", result.Entry.Description)
			}
			if !tc.race && !tc.sameSource {
				require.Zero(t, pages.calls)
			}
		})
	}
}

func TestBookmarkLinkWithoutMarkSavedCreatesAnUnsavedEntry(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := entryrepomocks.NewMockRepository(ctrl)
	sources := sourceapimocks.NewMockEntryReader(ctrl)
	targetID := uuid.New()
	link := "https://example.test/new"
	markSaved := false
	sources.EXPECT().GetManual(gomock.Any()).Return(manualSource(targetID), nil)
	repo.EXPECT().GetEntryByLink(gomock.Any(), link).Return(nil, apperr.ResourceNotFound.New("missing"))
	repo.EXPECT().CreateEntry(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e *domain.Entry) (*domain.Entry, error) { return e, nil })
	svc := service.New(repo, sources, nil)
	svc.SetPageMetadata(&pageStub{meta: service.PageMetadata{Title: "Fetched", Resolved: true}})
	// Act
	result, err := svc.BookmarkLink(context.Background(), service.BookmarkLinkInput{Link: link, MarkSaved: &markSaved})
	// Assert
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Nil(t, result.Entry.SavedAt)
	require.Equal(t, targetID, result.Entry.SourceID)
}
