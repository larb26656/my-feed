package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"

	"github.com/google/uuid"
	entrydomain "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	sourcedomain "github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func entryRepository(t *testing.T) (*Repository, *sourcedomain.Source, *sourcefix.Fixture) {
	t.Helper()
	pool := testkit.NewDatabase(t)
	// Compose the canonical Source fixture; keep local NewRepository to avoid an
	// import cycle with testkit/entry (same-package adapter tests).
	sources := sourcefix.New(t, pool)
	return NewRepository(pool), sources.RSS("News", "https://example.test/rss"), sources
}

func TestCreateEntryForActivePushRejectsInactiveDestination(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	sources := sourcefix.New(t, pool)
	source := sources.DeactivatedPush("Workflow")
	repo := NewRepository(pool)
	entry, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Too late", Link: "https://example.test/late"})
	require.NoError(t, err)

	// Act
	_, err = repo.CreateEntryForActivePush(context.Background(), entry)

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, entrydomain.ErrSourceDeactivated.Code, failure.Code)
}

func TestCreateEntryForActivePushWritesWhenDestinationIsActive(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	sources := sourcefix.New(t, pool)
	source := sources.Push("Workflow")
	repo := NewRepository(pool)
	entry, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Note", Body: "# Hi"})
	require.NoError(t, err)

	// Act
	created, err := repo.CreateEntryForActivePush(context.Background(), entry)

	// Assert
	require.NoError(t, err)
	require.Equal(t, entry.ID, created.ID)
	require.Equal(t, source.ID, created.SourceID)
}

func balancedFeedInstant(hours, minutes int) *time.Time {
	v := time.Date(2025, 1, 3, hours, minutes, 0, 0, time.UTC)
	return &v
}

func createBalancedEntry(t *testing.T, repo *Repository, sourceID uuid.UUID, title string, published *time.Time, created time.Time) *entrydomain.Entry {
	t.Helper()
	entry, err := entrydomain.NewEntry(sourceID, entrydomain.EntryMetadata{
		Title:       title,
		Link:        "https://example.test/" + title,
		PublishedAt: published,
	})
	require.NoError(t, err)
	entry.CreatedAt, entry.UpdatedAt = created, created
	_, err = repo.CreateEntry(context.Background(), entry)
	require.NoError(t, err)
	return entry
}

func TestBalancedFeedAppliesSourcePenaltyStepAndMaxCap(t *testing.T) {
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	created := initial.Add(-time.Minute)

	for _, tc := range []struct {
		name    string
		count   int
		index   int
		penalty time.Duration
	}{
		{name: "first Entry from a Source has no penalty", count: 2, index: 0, penalty: 0},
		{name: "second Entry subtracts one penalty step", count: 2, index: 1, penalty: 15 * time.Minute},
		{name: "twelfth Entry is capped at the max penalty", count: 12, index: 11, penalty: 2 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			repo, source, _ := entryRepository(t)
			var entries []*entrydomain.Entry
			for i := 0; i < tc.count; i++ {
				entries = append(entries, createBalancedEntry(t, repo, source.ID, fmt.Sprintf("high-%d", i), balancedFeedInstant(11, 59-i), created))
			}
			target := entries[tc.index]

			// Act
			rows, err := repo.ListBalanced(context.Background(), initial, nil, 100)

			// Assert
			require.NoError(t, err)
			positions := make(map[uuid.UUID]repository.BalancedFeedCursor, len(rows))
			for _, row := range rows {
				positions[row.Entry.ID] = row.Position
			}
			require.Equal(t, target.PublishedAt.Add(-tc.penalty).UnixNano(), positions[target.ID].Score)
		})
	}
}

func TestBalancedFeedResetsSourcePenaltyAcrossRankingWindows(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	created := initial.Add(-time.Minute)
	reset := createBalancedEntry(t, repo, source.ID, "reset", balancedFeedInstant(12, 0), created)
	previousBucket := createBalancedEntry(t, repo, source.ID, "previous-bucket", balancedFeedInstant(5, 59), created)

	// Act
	rows, err := repo.ListBalanced(context.Background(), initial, nil, 100)

	// Assert
	require.NoError(t, err)
	positions := make(map[uuid.UUID]repository.BalancedFeedCursor, len(rows))
	for _, row := range rows {
		positions[row.Entry.ID] = row.Position
	}
	require.Equal(t, reset.PublishedAt.UnixNano(), positions[reset.ID].Score)
	require.Equal(t, previousBucket.PublishedAt.UnixNano(), positions[previousBucket.ID].Score)
}

func TestBalancedFeedInterleavesEqualScoreEntriesAcrossSources(t *testing.T) {
	// Arrange
	repo, source, sources := entryRepository(t)
	other := sources.RSS("Other", "https://example.test/other")
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	created := initial.Add(-time.Minute)
	createBalancedEntry(t, repo, source.ID, "high-0", balancedFeedInstant(11, 59), created)
	high1 := createBalancedEntry(t, repo, source.ID, "high-1", balancedFeedInstant(11, 58), created)
	high2 := createBalancedEntry(t, repo, source.ID, "high-2", balancedFeedInstant(11, 57), created)
	otherEntry := createBalancedEntry(t, repo, other.ID, "other", balancedFeedInstant(11, 43), created)

	// Act
	rows, err := repo.ListBalanced(context.Background(), initial, nil, 100)

	// Assert
	require.NoError(t, err)
	positions := make(map[uuid.UUID]repository.BalancedFeedCursor, len(rows))
	order := make(map[uuid.UUID]int, len(rows))
	for i, row := range rows {
		positions[row.Entry.ID] = row.Position
		order[row.Entry.ID] = i
	}
	require.Less(t, order[high1.ID], order[otherEntry.ID])
	require.Equal(t, positions[high1.ID].Score, positions[otherEntry.ID].Score)
	require.Less(t, order[otherEntry.ID], order[high2.ID])
	require.Equal(t, otherEntry.PublishedAt.UnixNano(), positions[otherEntry.ID].Score)
}

func TestBalancedFeedUsesCreatedAtWhenPublishedAtIsMissing(t *testing.T) {
	// Arrange
	repo, _, sources := entryRepository(t)
	other := sources.RSS("Other", "https://example.test/other")
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	withoutPublished := createBalancedEntry(t, repo, other.ID, "no-published", nil, initial.Add(-time.Hour))

	// Act
	rows, err := repo.ListBalanced(context.Background(), initial, nil, 100)

	// Assert
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, withoutPublished.CreatedAt.UnixNano(), rows[0].Position.SortAt.UnixNano())
}

func TestBalancedFeedPlacesEntriesAtRecentWindowBoundary(t *testing.T) {
	// Arrange
	repo, source, sources := entryRepository(t)
	other := sources.RSS("Other", "https://example.test/other")
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	created := initial.Add(-time.Minute)
	boundary := initial.Add(-48 * time.Hour)
	boundaryEntry := createBalancedEntry(t, repo, source.ID, "boundary", &boundary, created)
	older := boundary.Add(-time.Second)
	oldEntry := createBalancedEntry(t, repo, source.ID, "older", &older, created)
	oldest := older.Add(-time.Hour)
	oldestEntry := createBalancedEntry(t, repo, other.ID, "oldest", &oldest, created)

	// Act
	rows, err := repo.ListBalanced(context.Background(), initial, nil, 100)

	// Assert
	require.NoError(t, err)
	positions := make(map[uuid.UUID]repository.BalancedFeedCursor, len(rows))
	order := make(map[uuid.UUID]int, len(rows))
	for i, row := range rows {
		positions[row.Entry.ID] = row.Position
		order[row.Entry.ID] = i
	}
	require.Equal(t, 0, positions[boundaryEntry.ID].Group)
	require.Equal(t, 1, positions[oldEntry.ID].Group)
	require.Less(t, order[boundaryEntry.ID], order[oldEntry.ID])
	require.Less(t, order[oldEntry.ID], order[oldestEntry.ID])
}

func TestBalancedFeedCursorWalkMatchesFullList(t *testing.T) {
	// Arrange
	repo, source, sources := entryRepository(t)
	other := sources.RSS("Other", "https://example.test/other")
	initial := time.Date(2025, 1, 3, 12, 0, 0, 0, time.UTC)
	created := initial.Add(-time.Minute)
	for i := 0; i < 5; i++ {
		createBalancedEntry(t, repo, source.ID, fmt.Sprintf("high-%d", i), balancedFeedInstant(11, 59-i), created)
	}
	createBalancedEntry(t, repo, other.ID, "other", balancedFeedInstant(11, 43), created)
	boundary := initial.Add(-48 * time.Hour)
	createBalancedEntry(t, repo, source.ID, "boundary", &boundary, created)
	older := boundary.Add(-time.Second)
	createBalancedEntry(t, repo, source.ID, "older", &older, created)
	all, err := repo.ListBalanced(context.Background(), initial, nil, 100)
	require.NoError(t, err)

	// Act
	var paged []uuid.UUID
	var after *repository.BalancedFeedCursor
	for {
		rows, err := repo.ListBalanced(context.Background(), initial, after, 3)
		require.NoError(t, err)
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			paged = append(paged, row.Entry.ID)
		}
		position := rows[len(rows)-1].Position
		after = &position
	}

	// Assert
	expected := make([]uuid.UUID, 0, len(all))
	for _, row := range all {
		expected = append(expected, row.Entry.ID)
	}
	require.Equal(t, expected, paged)
}

func TestSQLiteRejectsAnEntryWhoseSourceDoesNotExist(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano()

	// Act
	_, err := pool.Exec(`INSERT INTO entries (id, source_id, title, link, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, uuid.NewString(), uuid.NewString(), "Orphan", "https://example.test/orphan", now, now)

	// Assert
	require.Error(t, err, "SQLite must enforce the Source foreign key")
}

func TestSQLiteRejectsDuplicateEntrySourceAndLink(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	first, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "First", Link: "https://example.test/a"})
	require.NoError(t, err)
	_, err = repo.CreateEntry(context.Background(), first)
	require.NoError(t, err)
	duplicate, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Duplicate", Link: first.Link})
	require.NoError(t, err)

	// Act
	_, err = repo.CreateEntry(context.Background(), duplicate)

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.ResourceConflict.Code, failure.Code)
}

func TestSQLitePreservesPublicationTimestampPrecision(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	published := time.Date(2025, 4, 3, 2, 1, 0, 123456789, time.UTC)
	article, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "News", Link: "https://example.test/a", PublishedAt: &published})
	require.NoError(t, err)

	// Act
	created, err := repo.CreateEntry(context.Background(), article)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, created.PublishedAt)
	require.Equal(t, published.UnixNano(), created.PublishedAt.UnixNano())
}

func TestSQLitePersistsRefreshedMetadataAndReaderState(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	article, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Original", Link: "https://example.test/a"})
	require.NoError(t, err)
	_, err = repo.CreateEntry(context.Background(), article)
	require.NoError(t, err)
	published := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, article.RefreshMetadata(entrydomain.EntryMetadata{Title: "Updated", Link: article.Link, Description: "New summary", PublishedAt: &published}))
	readAt := published.Add(time.Minute)
	savedAt := published.Add(2 * time.Minute)
	article.MarkRead(readAt)
	article.MarkSaved(savedAt)

	// Act
	updated, err := repo.UpdateEntry(context.Background(), article)
	require.NoError(t, err)
	got, err := repo.GetEntryByID(context.Background(), article.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, "Updated", got.Title)
	require.Equal(t, "New summary", got.Description)
	require.NotNil(t, got.ReadAt)
	require.NotNil(t, got.SavedAt)
	require.Equal(t, readAt.UnixNano(), got.ReadAt.UnixNano())
	require.Equal(t, savedAt.UnixNano(), got.SavedAt.UnixNano())
	require.Equal(t, updated, got)
}

func TestSQLiteListsEntriesNewestFirst(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	older := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	var ids []uuid.UUID
	for i, at := range []time.Time{older, newer} {
		article, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "News", Link: []string{"https://example.test/old", "https://example.test/new"}[i], PublishedAt: &at})
		require.NoError(t, err)
		_, err = repo.CreateEntry(context.Background(), article)
		require.NoError(t, err)
		ids = append(ids, article.ID)
	}

	// Act
	entries, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{}, repository.EntryListSort{PublishedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Len(t, entries, 2)
	require.Equal(t, ids[1], entries[0].ID)
	require.Equal(t, ids[0], entries[1].ID)
}

func TestSQLiteListsSavedEntriesOfOneSourceType(t *testing.T) {
	// Arrange
	repo, rss, sources := entryRepository(t)
	push := sources.Push("Workflow")
	published := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	savedEarly := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	savedLate := time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)
	later := insertEntry(t, repo, rss.ID, "Later RSS", "https://example.test/later", &published, &savedLate, savedLate)
	earlier := insertEntry(t, repo, rss.ID, "Earlier RSS", "https://example.test/earlier", &published, &savedEarly, savedEarly)
	insertEntry(t, repo, rss.ID, "Unsaved RSS", "https://example.test/unsaved", &published, nil, published)
	insertEntry(t, repo, push.ID, "Push note", "https://example.test/push", &published, &savedLate, savedLate)
	rssType := "rss"
	criteria := repository.EntryListCriteria{SourceType: &rssType, SavedOnly: true}
	sort := repository.EntryListSort{SavedAtSort: "desc"}

	// Act
	page, err := repo.ListEntries(context.Background(), nil, criteria, sort, 1)
	require.NoError(t, err)
	next, err := repo.ListEntries(context.Background(), &repository.EntryListCursor{CreatedAt: page[0].CreatedAt, SavedAt: page[0].SavedAt, ID: page[0].ID}, criteria, sort, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{later.ID}, []uuid.UUID{page[0].ID})
	require.Equal(t, []uuid.UUID{earlier.ID}, []uuid.UUID{next[0].ID})
	require.Len(t, next, 1)
	youtube := "youtube"
	empty, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{SourceType: &youtube, SavedOnly: true}, sort, 10)
	require.NoError(t, err)
	require.Empty(t, empty)
}

func TestSQLiteListsSavedEntriesBySavedTimeInsteadOfPublicationTime(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	publishedEarly := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	publishedLate := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	savedEarly := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	savedLate := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	earlyPublish := insertEntry(t, repo, source.ID, "Early publish", "https://example.test/early", &publishedEarly, &savedLate, publishedEarly)
	latePublish := insertEntry(t, repo, source.ID, "Late publish", "https://example.test/late", &publishedLate, &savedEarly, publishedLate)

	// Act
	newestSaved, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{SavedOnly: true}, repository.EntryListSort{SavedAtSort: "desc"}, 10)
	require.NoError(t, err)
	oldestSaved, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{SavedOnly: true}, repository.EntryListSort{SavedAtSort: "asc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{earlyPublish.ID, latePublish.ID}, []uuid.UUID{newestSaved[0].ID, newestSaved[1].ID})
	require.Equal(t, []uuid.UUID{latePublish.ID, earlyPublish.ID}, []uuid.UUID{oldestSaved[0].ID, oldestSaved[1].ID})
}

func TestSQLiteSavedCursorContinuesFromTheSavedTime(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	published := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	laterPublished := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	savedFirst := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	savedSecond := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	savedThird := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	first := insertEntry(t, repo, source.ID, "First", "https://example.test/first", &laterPublished, &savedFirst, savedFirst)
	second := insertEntry(t, repo, source.ID, "Second", "https://example.test/second", &published, &savedSecond, savedSecond)
	third := insertEntry(t, repo, source.ID, "Third", "https://example.test/third", &laterPublished, &savedThird, savedThird)
	cursor := &repository.EntryListCursor{CreatedAt: second.CreatedAt, SavedAt: second.SavedAt, ID: second.ID}

	// Act
	entries, err := repo.ListEntries(context.Background(), cursor, repository.EntryListCriteria{SavedOnly: true}, repository.EntryListSort{SavedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{third.ID, first.ID}, []uuid.UUID{entries[0].ID, entries[1].ID})
}

func TestSQLiteSavedEntriesWithTheSameSavedTimeAreSortedByAscendingID(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	published := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	saved := published
	var ids []uuid.UUID
	for i, id := range []string{
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000003",
		"00000000-0000-0000-0000-000000000002",
	} {
		parsed := uuid.MustParse(id)
		insertEntryAt(t, repo, source.ID, parsed, "News", fmt.Sprintf("https://example.test/%d", i), &published, &saved, published)
		ids = append(ids, parsed)
	}

	// Act
	entries, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{SavedOnly: true}, repository.EntryListSort{SavedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{ids[0], ids[2], ids[1]}, []uuid.UUID{entries[0].ID, entries[1].ID, entries[2].ID})
}

func TestSQLiteListsRecordedEntriesByRecordedTimeInsteadOfPublicationTime(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	publishedEarly := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	publishedLate := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
	recordedEarly := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	recordedLate := time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)
	recordedEarlier := insertEntry(t, repo, source.ID, "Recorded earlier", "https://example.test/earlier", &publishedLate, nil, recordedEarly)
	recordedLater := insertEntry(t, repo, source.ID, "Recorded later", "https://example.test/later", &publishedEarly, nil, recordedLate)

	// Act
	newestRecorded, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{}, repository.EntryListSort{CreatedAtSort: "desc"}, 10)
	require.NoError(t, err)
	oldestRecorded, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{}, repository.EntryListSort{CreatedAtSort: "asc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{recordedLater.ID, recordedEarlier.ID}, []uuid.UUID{newestRecorded[0].ID, newestRecorded[1].ID})
	require.Equal(t, []uuid.UUID{recordedEarlier.ID, recordedLater.ID}, []uuid.UUID{oldestRecorded[0].ID, oldestRecorded[1].ID})
}

func TestSQLiteRecordedCursorContinuesFromTheRecordedTime(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	publishedEarly := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	publishedLate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	recordedFirst := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	recordedSecond := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	first := insertEntry(t, repo, source.ID, "First", "https://example.test/first", &publishedLate, nil, recordedFirst)
	second := insertEntry(t, repo, source.ID, "Second", "https://example.test/second", &publishedEarly, nil, recordedSecond)
	cursor := &repository.EntryListCursor{CreatedAt: second.CreatedAt, ID: second.ID}

	// Act
	entries, err := repo.ListEntries(context.Background(), cursor, repository.EntryListCriteria{}, repository.EntryListSort{CreatedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, first.ID, entries[0].ID)
}

func TestSQLiteDefaultOrderStillUsesPublicationTimeWhenSavedTimesDiffer(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	publishedEarly := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	publishedLate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	savedEarly := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	savedLate := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	earlyPublish := insertEntry(t, repo, source.ID, "Early publish", "https://example.test/early", &publishedEarly, &savedLate, publishedEarly)
	latePublish := insertEntry(t, repo, source.ID, "Late publish", "https://example.test/late", &publishedLate, &savedEarly, publishedEarly)

	// Act
	entries, err := repo.ListEntries(context.Background(), nil, repository.EntryListCriteria{}, repository.EntryListSort{PublishedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{latePublish.ID, earlyPublish.ID}, []uuid.UUID{entries[0].ID, entries[1].ID})
}

func TestSQLiteCursorReturnsOnlyEntriesAfterItsPosition(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	olderAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newerAt := olderAt.Add(time.Hour)
	older, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Older", Link: "https://example.test/old", PublishedAt: &olderAt})
	require.NoError(t, err)
	newer, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Newer", Link: "https://example.test/new", PublishedAt: &newerAt})
	require.NoError(t, err)
	for _, article := range []*entrydomain.Entry{older, newer} {
		_, err = repo.CreateEntry(context.Background(), article)
		require.NoError(t, err)
	}
	cursor := &repository.EntryListCursor{CreatedAt: newer.CreatedAt, PublishedAt: newer.PublishedAt, ID: newer.ID}

	// Act
	entries, err := repo.ListEntries(context.Background(), cursor, repository.EntryListCriteria{}, repository.EntryListSort{PublishedAtSort: "desc"}, 10)

	// Assert
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, older.ID, entries[0].ID)
}

func TestSQLiteEntrySurvivesClosingAndReopeningTheDatabase(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "entries.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	testkit.Migrate(t, db)
	sources := sourcefix.New(t, &database.Pool{DB: db})
	source := sources.RSS("News", "https://example.test/rss")
	article, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "Persisted", Link: "https://example.test/a"})
	require.NoError(t, err)
	savedAt := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	article.MarkSaved(savedAt)
	_, err = NewRepository(db).CreateEntry(context.Background(), article)
	require.NoError(t, err)
	require.NoError(t, db.Close())

	// Act
	db, err = sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	got, err := NewRepository(db).GetEntryByID(context.Background(), article.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, article.ID, got.ID)
	require.Equal(t, "Persisted", got.Title)
	require.NotNil(t, got.SavedAt)
	require.Equal(t, savedAt.UnixNano(), got.SavedAt.UnixNano())
}

func TestSQLiteFindsAnEntryByItsSourceAndLink(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	article, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "News", Link: "https://example.test/a"})
	require.NoError(t, err)
	_, err = repo.CreateEntry(context.Background(), article)
	require.NoError(t, err)

	// Act
	got, err := repo.GetEntryByLink(context.Background(), article.Link)

	// Assert
	require.NoError(t, err)
	require.Equal(t, article.ID, got.ID)
}

func insertEntry(t *testing.T, repo *Repository, sourceID uuid.UUID, title, link string, published, saved *time.Time, created time.Time) *entrydomain.Entry {
	t.Helper()
	return insertEntryAt(t, repo, sourceID, uuid.Nil, title, link, published, saved, created)
}

func insertEntryAt(t *testing.T, repo *Repository, sourceID, id uuid.UUID, title, link string, published, saved *time.Time, created time.Time) *entrydomain.Entry {
	t.Helper()
	article, err := entrydomain.NewEntry(sourceID, entrydomain.EntryMetadata{Title: title, Link: link, PublishedAt: published})
	require.NoError(t, err)
	if id != uuid.Nil {
		article.ID = id
	}
	article.CreatedAt = created.UTC()
	article.UpdatedAt = created.UTC()
	if saved != nil {
		article.MarkSaved(saved.UTC())
	}
	_, err = repo.CreateEntry(context.Background(), article)
	require.NoError(t, err)
	return article
}

func TestSQLiteReturnsNotFoundForAMissingEntry(t *testing.T) {
	// Arrange
	repo, _, _ := entryRepository(t)

	// Act
	_, err := repo.GetEntryByID(context.Background(), uuid.New())

	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, apperr.KindNotFound, failure.Kind)
	require.Equal(t, "NOT_FOUND", failure.Code)
}

func TestSQLiteSortPriorityAndNullsLastAcrossPages(t *testing.T) {
	// Arrange
	repo, source, _ := entryRepository(t)
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	var entries []*entrydomain.Entry
	for i := 0; i < 4; i++ {
		e, err := entrydomain.NewEntry(source.ID, entrydomain.EntryMetadata{Title: "News", Link: fmt.Sprintf("https://example.test/sort-%d", i)})
		require.NoError(t, err)
		e.CreatedAt = base
		if i == 3 {
			e.CreatedAt = base.Add(time.Hour)
		}
		if i == 0 || i == 3 {
			at := base.Add(time.Hour)
			e.PublishedAt = &at
		}
		if i == 1 {
			at := base
			e.PublishedAt = &at
		}
		_, err = repo.CreateEntry(context.Background(), e)
		require.NoError(t, err)
		entries = append(entries, e)
	}
	for _, scenario := range []struct {
		name      string
		direction string
		want      []int
	}{
		{"ascending", "asc", []int{1, 0, 2, 3}},
		{"descending", "desc", []int{0, 1, 2, 3}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Act
			sort := repository.EntryListSort{CreatedAtSort: "asc", PublishedAtSort: sortoption.Direction(scenario.direction)}
			var after *repository.EntryListCursor
			var got []uuid.UUID
			for {
				page, err := repo.ListEntries(context.Background(), after, repository.EntryListCriteria{}, sort, 1)
				require.NoError(t, err)
				if len(page) == 0 {
					break
				}
				e := page[0]
				got = append(got, e.ID)
				after = &repository.EntryListCursor{CreatedAt: e.CreatedAt, PublishedAt: e.PublishedAt, SavedAt: e.SavedAt, ID: e.ID}
			}
			// Assert
			var want []uuid.UUID
			for _, i := range scenario.want {
				want = append(want, entries[i].ID)
			}
			require.Equal(t, want, got)
		})
	}
}

func TestConcurrentSourcesCannotInsertTheSameLink(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "race.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(2)
	testkit.Migrate(t, db)
	sourceFixture := sourcefix.New(t, &database.Pool{DB: db})
	sources := make([]*sourcedomain.Source, 2)
	entries := make([]*entrydomain.Entry, 2)
	for i := range sources {
		sources[i] = sourceFixture.RSS(fmt.Sprintf("Source %d", i), fmt.Sprintf("https://example.test/rss%d", i))
		entries[i], err = entrydomain.NewEntry(sources[i].ID, entrydomain.EntryMetadata{Title: "Article", Link: "https://example.test/shared"})
		require.NoError(t, err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, e := range entries {
		go func(e *entrydomain.Entry) {
			<-start
			_, err := NewRepository(db).CreateEntry(context.Background(), e)
			results <- err
		}(e)
	}
	close(start)
	successes, conflicts := 0, 0
	for range entries {
		err := <-results
		if err == nil {
			successes++
			continue
		}
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceConflict.Code, failure.Code)
		conflicts++
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, conflicts)
	got, err := NewRepository(db).GetEntryByLink(context.Background(), "https://example.test/shared")
	require.NoError(t, err)
	require.Contains(t, []uuid.UUID{entries[0].ID, entries[1].ID}, got.ID)
}
