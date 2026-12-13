package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	entrymocks "github.com/larb26656/my-feed/backend/internal/modules/entry/api/mocks"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcemocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	seenmocks "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/repository/mocks"
	story "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestStoriesRankByLatestUnseenEntryAndBreakTiesBySourceID(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	entries := entrymocks.NewMockActivityReader(ctrl)
	sources := sourcemocks.NewMockReader(ctrl)
	seen := seenmocks.NewMockRepository(ctrl)
	svc := story.New(entries, sources, seen)
	ctx := context.Background()
	now := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	first := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	second := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	older := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	recent := now.Add(-time.Hour)
	entries.EXPECT().ListRecentActivity(ctx, now.Add(-48*time.Hour)).Return([]entryapi.EntryActivity{
		{SourceID: older, RecordedAt: now, Sequence: 4},
		{SourceID: second, RecordedAt: recent, Sequence: 3},
		{SourceID: first, RecordedAt: recent, Sequence: 2},
		{SourceID: older, RecordedAt: now.Add(-2 * time.Hour), Sequence: 5},
		{SourceID: first, RecordedAt: now.Add(-3 * time.Hour), Sequence: 1},
	}, nil)
	seen.EXPECT().ListBoundaries(ctx).Return(map[uuid.UUID]int64{older: 4}, nil)
	sources.EXPECT().ListActive(ctx).Return([]sourceapi.SourceRef{
		{ID: first, Type: sourceapi.SourceTypePush, Active: true},
		{ID: second, Type: sourceapi.SourceTypePush, Active: true},
		{ID: older, Type: sourceapi.SourceTypePush, Active: true},
	}, nil)

	// Act
	got, err := svc.List(ctx, now)

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 3)
	require.Equal(t, []uuid.UUID{first, second, older}, []uuid.UUID{got[0].ID, got[1].ID, got[2].ID})
}

func TestStoriesIncludeTheManualSavedLinksSource(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	entries := entrymocks.NewMockActivityReader(ctrl)
	sources := sourcemocks.NewMockReader(ctrl)
	seen := seenmocks.NewMockRepository(ctrl)
	svc := story.New(entries, sources, seen)
	ctx := context.Background()
	now := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	saved := uuid.MustParse("00000000-0000-0000-0000-000000000010")
	news := uuid.MustParse("00000000-0000-0000-0000-000000000011")
	entries.EXPECT().ListRecentActivity(ctx, now.Add(-48*time.Hour)).Return([]entryapi.EntryActivity{
		{SourceID: saved, RecordedAt: now.Add(-time.Minute), Sequence: 2},
		{SourceID: news, RecordedAt: now.Add(-2 * time.Hour), Sequence: 1},
	}, nil)
	seen.EXPECT().ListBoundaries(ctx).Return(map[uuid.UUID]int64{}, nil)
	sources.EXPECT().ListActive(ctx).Return([]sourceapi.SourceRef{
		{ID: news, Name: "News", Type: sourceapi.SourceTypeRSS, Active: true},
		{ID: saved, Name: "Saved links", Type: sourceapi.SourceTypeManual, Active: true},
	}, nil)

	// Act
	got, err := svc.List(ctx, now)

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, saved, got[0].ID)
	require.Equal(t, "Saved links", got[0].Name)
	require.Empty(t, got[0].ProfileImageID)
	require.Equal(t, news, got[1].ID)
}

func TestStoriesKeepOtherSourcesWhenOneIsDeletedDuringListing(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	entries := entrymocks.NewMockActivityReader(ctrl)
	sources := sourcemocks.NewMockReader(ctrl)
	seen := seenmocks.NewMockRepository(ctrl)
	svc := story.New(entries, sources, seen)
	ctx := context.Background()
	now := time.Date(2026, 1, 4, 12, 0, 0, 0, time.UTC)
	deleted, active := uuid.New(), uuid.New()
	entries.EXPECT().ListRecentActivity(ctx, now.Add(-48*time.Hour)).Return([]entryapi.EntryActivity{
		{SourceID: deleted, RecordedAt: now, Sequence: 1},
		{SourceID: active, RecordedAt: now, Sequence: 2},
	}, nil)
	seen.EXPECT().ListBoundaries(ctx).Return(map[uuid.UUID]int64{}, nil)
	sources.EXPECT().ListActive(ctx).Return([]sourceapi.SourceRef{
		{ID: active, Type: sourceapi.SourceTypePush, Active: true},
	}, nil)

	// Act
	got, err := svc.List(ctx, now)

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, active, got[0].ID)
}
