package http_test

import (
	"fmt"
	"net/url"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/cursor"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestFeedDefaultsToNewestAndRejectsInvalidModes(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed", nil, 200))

	// Assert
	require.Empty(t, page.Data)

	// Act & Assert
	testkit.Request(t, router, "GET", "/api/v1/feed?mode=invalid", nil, 400)
	testkit.Request(t, router, "GET", "/api/v1/feed?mode=", nil, 400)
}

func TestFeedChronologicalPaginationAndCursorIsolation(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := rssSource(t, router)
	var tied []string
	for i := 0; i < 2; i++ {
		e := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Tied", "link": fmt.Sprintf("https://example.test/tie-%d", i), "publishedAt": "2025-01-01T00:00:00Z"}, 201))
		tied = append(tied, e.ID)
	}
	sort.Strings(tied)
	newer := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Newer", "link": "https://example.test/newer", "publishedAt": "2026-01-01T00:00:00Z"}, 201))
	unknown := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Unknown", "link": "https://example.test/unknown"}, 201))
	for _, tc := range []struct {
		mode     string
		expected []string
	}{{"newest", []string{newer.ID, tied[0], tied[1], unknown.ID}}, {"oldest", []string{tied[0], tied[1], newer.ID, unknown.ID}}} {
		// Act
		first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode="+tc.mode+"&pageSize=2", nil, 200))
		// Assert
		require.Equal(t, tc.expected[:2], idsOf(first.Data))
		require.NotEmpty(t, first.Meta.NextCursor)

		// Act
		cursor := url.QueryEscape(first.Meta.NextCursor)
		second := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode="+tc.mode+"&pageSize=2&cursor="+cursor, nil, 200))
		// Assert
		require.Equal(t, tc.expected[2:], idsOf(second.Data))
		require.Empty(t, second.Meta.NextCursor)
		other := "oldest"
		if tc.mode == other {
			other = "newest"
		}
		// Act & Assert
		require.Equal(t, "VALIDATION", testkit.DecodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode="+other+"&cursor="+cursor, nil, 400)).Code)
		testkit.Request(t, router, "GET", "/api/v1/entries?cursor="+cursor, nil, 400)
	}

	// Act
	entries := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries?pageSize=1", nil, 200))
	// Act & Assert
	for _, query := range []string{"pageSize=0", "pageSize=101", "cursor=bad", "cursor=" + url.QueryEscape(entries.Meta.NextCursor)} {
		require.Equal(t, "VALIDATION", testkit.DecodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/feed?"+query, nil, 400)).Code)
	}
}

func TestBalancedFeedRanksSourcesAndContinuesIntoHistory(t *testing.T) {
	// Arrange
	router := api.New(t)
	a := rssSource(t, router)
	b := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": "Other", "type": "rss", "config": map[string]any{"url": "https://example.test/other"}}, 201)).ID
	now := time.Now().UTC()
	add := func(source, name string, when time.Time) string {
		return testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": name, "link": "https://example.test/" + name, "publishedAt": when.Format(time.RFC3339)}, 201)).ID
	}
	a1 := add(a, "a1", now.Add(-time.Hour))
	a2 := add(a, "a2", now.Add(-2*time.Hour))
	b1 := add(b, "b1", now.Add(-3*time.Hour))
	old := add(b, "old", now.Add(-8*24*time.Hour))

	// Act
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?pageSize=2", nil, 200))
	// Assert
	require.Equal(t, []string{a1, a2}, idsOf(first.Data))

	// Act
	second := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=balanced&pageSize=2&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 200))
	// Assert
	require.Equal(t, []string{b1, old}, idsOf(second.Data))
	require.Empty(t, second.Meta.NextCursor)
}

func TestBalancedFeedRejectsLegacyCursor(t *testing.T) {
	// Arrange
	router := api.New(t)
	legacy, err := cursor.Encode(map[string]any{"version": 1, "mode": "balanced", "position": map[string]any{"initial": time.Now().UTC(), "group": 0, "rank": 1, "sortAt": time.Now().UTC(), "id": uuid.New()}})
	require.NoError(t, err)

	// Act & Assert
	require.Equal(t, "VALIDATION", testkit.DecodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/feed?cursor="+url.QueryEscape(legacy), nil, 400)).Code)
}

func TestBalancedFeedKeepsSnapshotAndTiesAcrossPages(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := rssSource(t, router)
	now := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	var ids []string
	for i := 0; i < 3; i++ {
		e := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Tied", "link": fmt.Sprintf("https://example.test/balanced-%d", i), "publishedAt": now}, 201))
		ids = append(ids, e.ID)
	}
	sort.Strings(ids)

	// Act
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=balanced&pageSize=1", nil, 200))
	// Assert
	require.Equal(t, ids[:1], idsOf(first.Data))

	// Act & Assert
	testkit.Request(t, router, "GET", "/api/v1/feed?mode=newest&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 400)

	// Arrange
	later := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Later", "link": "https://example.test/later", "publishedAt": now}, 201))
	cursor := first.Meta.NextCursor

	// Act
	var remaining []string
	for cursor != "" {
		page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=balanced&pageSize=1&cursor="+url.QueryEscape(cursor), nil, 200))
		remaining = append(remaining, idsOf(page.Data)...)
		cursor = page.Meta.NextCursor
	}
	// Assert
	require.Equal(t, ids[1:], remaining)

	// Act
	fresh := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=balanced", nil, 200))
	// Assert
	require.Contains(t, idsOf(fresh.Data), later.ID)
}

func TestBalancedFeedExcludesEntriesRecordedAfterFirstPageUntilRefresh(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := rssSource(t, router)
	now := time.Now().UTC()
	add := func(name string, published time.Time) string {
		return testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": name, "link": "https://example.test/anchor-" + name, "publishedAt": published.Format(time.RFC3339)}, 201)).ID
	}
	firstID := add("first", now.Add(-time.Hour))
	secondID := add("second", now.Add(-2*time.Hour))
	oldID := add("old", now.Add(-10*24*time.Hour))

	// Act
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?pageSize=1", nil, 200))
	// Assert
	require.Equal(t, []string{firstID}, idsOf(first.Data))

	// Arrange
	laterRecent := add("later-recent", now.Add(-30*time.Minute))
	laterOld := add("later-old", now.Add(-9*24*time.Hour))

	// Act
	var continued []string
	for cursor := first.Meta.NextCursor; cursor != ""; {
		page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?pageSize=1&cursor="+url.QueryEscape(cursor), nil, 200))
		continued = append(continued, idsOf(page.Data)...)
		cursor = page.Meta.NextCursor
	}
	// Assert
	require.Equal(t, []string{secondID, oldID}, continued)

	// Act
	fresh := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed", nil, 200))
	// Assert
	require.Equal(t, []string{laterRecent, firstID, secondID, laterOld, oldID}, idsOf(fresh.Data))
}

func TestBalancedFeedIncludesManualAndDeactivatedSourceAndUsesRecordedTime(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := rssSource(t, router)
	old := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source, "title": "Old", "link": "https://example.test/old", "publishedAt": "2020-01-01T00:00:00Z"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/sources/"+source+"/deactivate", nil, 200)
	manual := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Manual", "link": "https://example.test/manual"}, 201))

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=balanced", nil, 200))
	// Assert
	require.Equal(t, []string{manual.ID, old.ID}, idsOf(page.Data))
}
