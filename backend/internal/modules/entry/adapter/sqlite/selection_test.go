package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestSelectionUsesFixedSourceRoundsAndFilters(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sources := sourcefix.New(t, pool)
	a := sources.Push("A")
	b := sources.DeactivatedPush("B")
	c := sources.ManualSavedLinks()
	repo := NewRepository(pool)
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	t1 := start.Add(20 * time.Hour)
	t2 := start.Add(10 * time.Hour)
	a1 := createBalancedEntry(t, repo, a.ID, "a1", &t1, start)
	a2 := createBalancedEntry(t, repo, a.ID, "a2", &t2, start)
	b1 := createBalancedEntry(t, repo, b.ID, "b1", nil, start.Add(time.Hour))
	createBalancedEntry(t, repo, c.ID, "outside", &end, start)
	f := repository.SelectionFilter{Start: start, End: end}
	// Act
	got, err := repo.PickEntries(ctx, f, 10)
	// Assert
	require.NoError(t, err)
	require.Len(t, got, 3)
	require.Equal(t, []uuid.UUID{a1.ID, b1.ID, a2.ID}, []uuid.UUID{got[0].ID, got[1].ID, got[2].ID})
	again, err := repo.PickEntries(ctx, f, 2)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{a1.ID, b1.ID}, []uuid.UUID{again[0].ID, again[1].ID})
	a1.MarkRead(start)
	_, err = repo.UpdateEntry(ctx, a1)
	require.NoError(t, err)
	f.UnreadOnly = true
	f.SourceIDs = []uuid.UUID{a.ID, b.ID}
	got, err = repo.PickEntries(ctx, f, 10)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, a2.ID, got[0].ID)
}

func TestSourceCountsIncludeEmptySourcesAndPaginate(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sf := sourcefix.New(t, pool)
	a := sf.Push("A")
	b := sf.DeactivatedPush("B")
	repo := NewRepository(pool)
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	createBalancedEntry(t, repo, a.ID, "a", nil, start)
	f := repository.SelectionFilter{Start: start, End: start.Add(time.Hour)}
	// Act
	first, err := repo.ListSourceEntryCounts(ctx, f, "", 1)
	require.NoError(t, err)
	second, err := repo.ListSourceEntryCounts(ctx, f, first[0].SourceID.String(), 1)
	// Assert
	require.NoError(t, err)
	require.Len(t, second, 1)
	counts := map[uuid.UUID]int{first[0].SourceID: first[0].Count, second[0].SourceID: second[0].Count}
	require.Equal(t, 1, counts[a.ID])
	require.Equal(t, 0, counts[b.ID])
}

func TestSelectionBreaksTiesAndHonorsTimeBoundaries(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	sf := sourcefix.New(t, pool)
	a := sf.Push("A")
	b := sf.Push("B")
	repo := NewRepository(pool)
	start := time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	same := start.Add(time.Minute)
	a1 := createBalancedEntry(t, repo, a.ID, "a1", &same, start)
	a2 := createBalancedEntry(t, repo, a.ID, "a2", &same, start)
	b1 := createBalancedEntry(t, repo, b.ID, "b1", &same, start)
	createBalancedEntry(t, repo, b.ID, "end", &end, start)
	createBalancedEntry(t, repo, b.ID, "before", nil, start.Add(-time.Nanosecond))
	boundary := createBalancedEntry(t, repo, b.ID, "start", nil, start)
	// Act
	got, err := repo.PickEntries(ctx, repository.SelectionFilter{Start: start, End: end}, 10)
	// Assert
	require.NoError(t, err)
	require.Len(t, got, 4)
	if a.ID.String() < b.ID.String() {
		require.Equal(t, a.ID, got[0].SourceID)
		require.Equal(t, b1.ID, got[1].ID)
	} else {
		require.Equal(t, b1.ID, got[0].ID)
		require.Equal(t, a.ID, got[1].SourceID)
	}
	aFirst, aSecond := a1.ID, a2.ID
	if aFirst.String() > aSecond.String() {
		aFirst, aSecond = aSecond, aFirst
	}
	var aIDs []uuid.UUID
	for _, e := range got {
		if e.SourceID == a.ID {
			aIDs = append(aIDs, e.ID)
		}
	}
	require.Equal(t, []uuid.UUID{aFirst, aSecond}, aIDs)
	if a.ID.String() < b.ID.String() {
		require.Equal(t, boundary.ID, got[3].ID)
	} else {
		require.Equal(t, boundary.ID, got[2].ID)
	}
}
