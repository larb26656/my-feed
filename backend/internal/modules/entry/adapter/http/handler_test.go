package http_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/cursor"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	entryfix "github.com/larb26656/my-feed/backend/internal/testkit/entry"
	"github.com/stretchr/testify/require"
)

type entry struct {
	ID, SourceID, Title, Link, Description, CreatedAt, UpdatedAt string
	Body                                                         *string
	Thumbnail, PublishedAt, ReadAt, SavedAt                      *string
}

func rssSource(t *testing.T, router http.Handler) string {
	t.Helper()
	response := testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": "Daily news", "type": "rss", "config": map[string]any{"url": "https://example.test/rss"},
	}, 201)
	return testkit.DecodeSuccess[struct{ ID string }](t, response).ID
}

func TestIngestingANewArticleReturnsItsIdentityAndMetadata(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/article"}

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 201))

	// Assert
	require.NotEmpty(t, created.ID)
	require.Equal(t, sourceID, created.SourceID)
	require.Equal(t, article["title"], created.Title)
	require.Equal(t, article["link"], created.Link)
	require.Nil(t, created.ReadAt)
	require.Nil(t, created.SavedAt)
}

func TestIngestingTheSameArticleDoesNotCreateADuplicate(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/article"}
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 201))

	// Act
	repeated := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 200))
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Equal(t, first.ID, repeated.ID)
	require.Equal(t, first.CreatedAt, repeated.CreatedAt)
	require.Len(t, page.Data, 1)
	require.Equal(t, first.ID, page.Data[0].ID)
}

func TestReingestionPersistsRefreshedMetadata(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := map[string]any{"sourceId": sourceID, "title": "Original", "link": "https://example.test/article"}
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 201))
	article["title"] = "Updated headline"
	article["description"] = "Updated summary"
	article["thumbnail"] = "https://example.test/photo.png"
	article["publishedAt"] = "2025-01-02T03:04:05Z"

	// Act
	refreshed := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 200))
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+first.ID, nil, 200))

	// Assert
	require.Equal(t, first.ID, refreshed.ID)
	require.Equal(t, first.CreatedAt, refreshed.CreatedAt)
	require.Equal(t, "Updated headline", got.Title)
	require.Equal(t, "Updated summary", got.Description)
	require.NotNil(t, got.Thumbnail)
	require.Equal(t, article["thumbnail"], *got.Thumbnail)
	require.NotNil(t, got.PublishedAt)
	require.Equal(t, article["publishedAt"], *got.PublishedAt)
	require.Equal(t, refreshed, got)
}

func TestReingestionPreservesReadAndSavedChoices(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := map[string]string{"sourceId": sourceID, "title": "Original", "link": "https://example.test/article"}
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 201))
	path := "/api/v1/entries/" + first.ID
	read := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/read", nil, 200))
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/save", nil, 200))
	require.NotNil(t, read.ReadAt)
	require.NotNil(t, saved.SavedAt)
	article["title"] = "Updated headline"

	// Act
	testkit.Request(t, router, "POST", "/api/v1/entries/", article, 200)
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", path, nil, 200))

	// Assert
	require.Equal(t, read.ReadAt, got.ReadAt)
	require.Equal(t, saved.SavedAt, got.SavedAt)
}

func TestSavingALinkAssignsTheSystemManualSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	sources := testkit.DecodeSuccess[[]struct{ ID, Type string }](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	require.Len(t, sources, 1)
	require.Equal(t, "manual", sources[0].Type)

	// Act
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Bookmark", "link": "https://example.test/article", "publishedAt": "2025-01-02T10:04:05.123+07:00"}, 201))

	// Assert
	require.Equal(t, sources[0].ID, saved.SourceID)
	require.NotNil(t, saved.PublishedAt)
	require.Equal(t, "2025-01-02T03:04:05.123Z", *saved.PublishedAt)
}

func TestSavingTheSameLinkRefreshesTheExistingBookmark(t *testing.T) {
	// Arrange
	router := api.New(t)
	article := map[string]string{"title": "Original", "link": "https://example.test/article"}
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", article, 201))
	article["title"] = "Updated bookmark"

	// Act
	refreshed := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", article, 200))

	// Assert
	require.Equal(t, first.ID, refreshed.ID)
	require.Equal(t, "Updated bookmark", refreshed.Title)
}

func TestTheSameLinkUnderManualAndRSSSourcesKeepsFirstIdentity(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := map[string]string{"title": "Bookmark", "link": "https://example.test/shared"}
	manual := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", article, 201))
	article["sourceId"] = sourceID

	// Act
	rss := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", article, 200))

	// Assert
	require.Equal(t, manual.ID, rss.ID)
	require.Equal(t, manual.SourceID, rss.SourceID)
}

func TestSavingAnUnreadArticleLeavesItUnread(t *testing.T) {
	// Arrange
	router := api.New(t)
	article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201))

	// Act
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/"+article.ID+"/save", nil, 200))

	// Assert
	require.NotNil(t, saved.SavedAt)
	require.Nil(t, saved.ReadAt)
}

func TestMarkingASavedArticleReadPreservesItsSavedChoice(t *testing.T) {
	// Arrange
	router := api.New(t)
	article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201))
	path := "/api/v1/entries/" + article.ID
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/save", nil, 200))
	require.NotNil(t, saved.SavedAt)

	// Act
	read := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/read", nil, 200))

	// Assert
	require.NotNil(t, read.ReadAt)
	require.Equal(t, saved.SavedAt, read.SavedAt)
}

func TestClearingReadPreservesTheSavedChoice(t *testing.T) {
	// Arrange
	router := api.New(t)
	article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201))
	path := "/api/v1/entries/" + article.ID
	testkit.Request(t, router, "POST", path+"/read", nil, 200)
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/save", nil, 200))
	require.NotNil(t, saved.ReadAt)
	require.NotNil(t, saved.SavedAt)

	// Act
	unread := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/clear-read", nil, 200))

	// Assert
	require.Nil(t, unread.ReadAt)
	require.Equal(t, saved.SavedAt, unread.SavedAt)
}

func TestClearingSavedPreservesTheReadChoice(t *testing.T) {
	// Arrange
	router := api.New(t)
	article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201))
	path := "/api/v1/entries/" + article.ID
	testkit.Request(t, router, "POST", path+"/save", nil, 200)
	read := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/read", nil, 200))
	require.NotNil(t, read.ReadAt)
	require.NotNil(t, read.SavedAt)

	// Act
	cleared := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", path+"/clear-save", nil, 200))

	// Assert
	require.Nil(t, cleared.SavedAt)
	require.Equal(t, read.ReadAt, cleared.ReadAt)
}

func TestSavedCountIncludesOnlyCurrentlySavedArticles(t *testing.T) {
	for _, scenario := range []struct {
		name                    string
		hasArticle, save, clear bool
		count                   int
	}{
		{name: "empty library", count: 0},
		{name: "unsaved article", hasArticle: true, count: 0},
		{name: "saved article", hasArticle: true, save: true, count: 1},
		{name: "cleared bookmark", hasArticle: true, save: true, clear: true, count: 0},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			if scenario.hasArticle {
				article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201))
				path := "/api/v1/entries/" + article.ID
				if scenario.save {
					testkit.Request(t, router, "POST", path+"/save", nil, 200)
				}
				if scenario.clear {
					testkit.Request(t, router, "POST", path+"/clear-save", nil, 200)
				}
			}

			// Act
			count := testkit.DecodeSuccess[struct{ Count int }](t, testkit.Request(t, router, "GET", "/api/v1/entries/saved-count", nil, 200))

			// Assert
			require.Equal(t, scenario.count, count.Count)
		})
	}
}

func TestEntriesWithTheSamePublicationTimeAreSortedByAscendingID(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	var ids []string
	for i := 0; i < 3; i++ {
		article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": fmt.Sprintf("https://example.test/%d", i), "publishedAt": "2025-01-01T00:00:00Z"}, 201))
		ids = append(ids, article.ID)
	}
	sort.Strings(ids)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Len(t, page.Data, 3)
	require.Equal(t, ids, []string{page.Data[0].ID, page.Data[1].ID, page.Data[2].ID})
}

func TestPaginationContinuesPastTiedTimestampsWithoutRepeatingOrSkippingArticles(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	var ids []string
	for i := 0; i < 3; i++ {
		article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": fmt.Sprintf("https://example.test/%d", i), "publishedAt": "2025-01-01T00:00:00Z"}, 201))
		ids = append(ids, article.ID)
	}
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=2", nil, 200))
	require.Len(t, first.Data, 2)
	require.NotEmpty(t, first.Meta.NextCursor)

	// Act
	second := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=2&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 200))

	// Assert
	require.Len(t, second.Data, 1)
	require.Empty(t, second.Meta.NextCursor)
	require.ElementsMatch(t, ids, []string{first.Data[0].ID, first.Data[1].ID, second.Data[0].ID})
}

func TestANewerArrivalDoesNotShiftTheNextPage(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	older := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Older", "link": "https://example.test/older", "publishedAt": "2024-01-01T00:00:00Z"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Newer", "link": "https://example.test/newer", "publishedAt": "2025-01-01T00:00:00Z"}, 201)
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=1", nil, 200))
	require.NotEmpty(t, first.Meta.NextCursor)
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Breaking", "link": "https://example.test/breaking", "publishedAt": "2026-01-01T00:00:00Z"}, 201)

	// Act
	second := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=1&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 200))

	// Assert
	require.Len(t, second.Data, 1)
	require.Equal(t, older.ID, second.Data[0].ID)
	require.Empty(t, second.Meta.NextCursor)
}

func TestACursorCannotBeReusedWithDifferentFilters(t *testing.T) {
	// Arrange
	router := api.New(t)
	for i := 0; i < 2; i++ {
		testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": fmt.Sprintf("https://example.test/%d", i)}, 201)
	}
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=1", nil, 200))
	require.NotEmpty(t, first.Meta.NextCursor)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/entries/?savedOnly=true&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
	require.Equal(t, "cursor does not match criteria", failure.Message)
}

func TestInvalidEntryRequestsReturnUsefulBusinessErrors(t *testing.T) {
	// Arrange: immutable request data.
	missing := uuid.NewString()
	for _, scenario := range []struct {
		name, method, path, body string
		status                   int
		code, message            string
	}{
		{"malformed JSON", "POST", "/api/v1/entries/", "{", 400, "VALIDATION", "Invalid JSON body"},
		{"invalid source ID", "POST", "/api/v1/entries/", `{"sourceId":"bad"}`, 400, "VALIDATION", "Invalid JSON body"},
		{"omitted source ID", "POST", "/api/v1/entries/", `{"title":"News","link":"https://example.test/a"}`, 400, "VALIDATION", "Validation failed"},
		{"nil UUID", "POST", "/api/v1/entries/", `{"sourceId":"00000000-0000-0000-0000-000000000000","title":"News","link":"https://example.test/a"}`, 400, "VALIDATION", "Validation failed"},
		{"missing title and link", "POST", "/api/v1/entries/", fmt.Sprintf(`{"sourceId":%q}`, missing), 400, "VALIDATION", "Validation failed"},
		{"invalid publication time", "POST", "/api/v1/entries/save-link", `{"title":"News","link":"https://example.test/a","publishedAt":"yesterday"}`, 400, "VALIDATION", "Invalid JSON body"},
		{"missing source", "POST", "/api/v1/entries/", fmt.Sprintf(`{"sourceId":%q,"title":"A","link":"https://example.test/a"}`, missing), 404, "NOT_FOUND", "source not found"},
		{"invalid entry ID", "GET", "/api/v1/entries/bad", "", 400, "VALIDATION", "invalid entry id"},
		{"missing entry", "GET", "/api/v1/entries/" + missing, "", 404, "NOT_FOUND", "entry not found"},
		{"invalid cursor", "GET", "/api/v1/entries/?cursor=bad", "", 400, "VALIDATION", "invalid cursor"},
		{"invalid page size", "GET", "/api/v1/entries/?pageSize=many", "", 400, "VALIDATION", "Invalid query parameters"},
		{"invalid unread filter", "GET", "/api/v1/entries/?unread=yes", "", 400, "VALIDATION", "Invalid query parameters"},
		{"invalid saved filter", "GET", "/api/v1/entries/?savedOnly=yes", "", 400, "VALIDATION", "Invalid query parameters"},
		{"invalid source filter", "GET", "/api/v1/entries/?sourceId=bad", "", 400, "VALIDATION", "Invalid query parameters"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Arrange
			router := api.New(t)

			// Act: submit the request that should be rejected.
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, scenario.method, scenario.path, scenario.body, scenario.status))

			// Assert
			require.Equal(t, scenario.code, failure.Code)
			require.Equal(t, scenario.message, failure.Message)
		})
	}
}

func TestSaveLinkReturnsValidationDetails(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	response := testkit.Request(t, router, "POST", "/api/v1/entries/save-link",
		map[string]string{"link": "https://example.test"}, http.StatusBadRequest)

	// Assert
	failure := testkit.DecodeFailure(t, response)
	require.Equal(t, "VALIDATION", failure.Code)
	require.Contains(t, response.Body.String(), `"rule":"required"`)
	require.Contains(t, response.Body.String(), `"detail":{"fields":`)
}

func TestReaderActionsOnMissingArticlesReturnNotFound(t *testing.T) {
	// Arrange: immutable request data.
	missing := uuid.NewString()
	for _, action := range []string{"read", "save", "clear-read", "clear-save"} {
		t.Run("missing article cannot "+action, func(t *testing.T) {
			// Arrange
			router := api.New(t)

			// Act: submit the request that should be rejected.
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/"+missing+"/"+action, nil, 404))

			// Assert
			require.Equal(t, "NOT_FOUND", failure.Code)
		})
	}
}

func TestIngestionRejectsManualSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	sources := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	require.Len(t, sources, 1)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sources[0].ID, "title": "News", "link": "https://example.test/a"}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
	require.Equal(t, "ingest can only record Entries into fetchable Sources", failure.Message)
}

func TestIngestionRejectsPushSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Workflow")

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": pushID, "title": "News", "link": "https://example.test/push-ingest",
	}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
	require.Equal(t, "ingest can only record Entries into fetchable Sources", failure.Message)
}

func TestIngestionRejectsBlankMetadata(t *testing.T) {
	for _, scenario := range []struct{ name, title, link string }{
		{"blank title", " ", "https://example.test/a"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			sourceID := rssSource(t, router)

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": scenario.title, "link": scenario.link}, 400))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		})
	}
}

func TestIngestionRejectsPausedRSSSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	testkit.Request(t, router, "POST", "/api/v1/sources/"+sourceID+"/deactivate", nil, 200)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/a"}, 409))

	// Assert
	require.Equal(t, "SOURCE_DEACTIVATED", failure.Code)
	require.Equal(t, "cannot ingest into a deactivated source", failure.Message)
}

func TestPausingASourceDoesNotHideItsExistingArticles(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/a"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/sources/"+sourceID+"/deactivate", nil, 200)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Len(t, page.Data, 1)
	require.Equal(t, article.ID, page.Data[0].ID)
}

func TestSourceFilterReturnsOnlyArticlesFromThatSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	rss := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/rss-article"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Bookmark", "link": "https://example.test/manual"}, 201)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))

	// Assert
	require.Len(t, page.Data, 1)
	require.Equal(t, rss.ID, page.Data[0].ID)
}

func TestUnreadAndSavedFiltersCanBeCombinedWithASourceFilter(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	var articles []entry
	for i := 0; i < 3; i++ {
		article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": fmt.Sprintf("https://example.test/%d", i)}, 201))
		articles = append(articles, article)
	}
	for _, article := range articles[:2] {
		testkit.Request(t, router, "POST", "/api/v1/entries/"+article.ID+"/save", nil, 200)
	}
	testkit.Request(t, router, "POST", "/api/v1/entries/"+articles[0].ID+"/read", nil, 200)
	manual := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Bookmark", "link": "https://example.test/manual"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/"+manual.ID+"/save", nil, 200)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID+"&unread=true&savedOnly=true", nil, 200))

	// Assert
	require.Len(t, page.Data, 1)
	require.Equal(t, articles[1].ID, page.Data[0].ID)
}

func TestSavedFilterIncludesBookmarksAcrossSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	rss := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": "https://example.test/rss-article"}, 201))
	manual := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Bookmark", "link": "https://example.test/manual"}, 201))
	for _, article := range []entry{rss, manual} {
		testkit.Request(t, router, "POST", "/api/v1/entries/"+article.ID+"/save", nil, 200)
	}
	testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Unsaved", "link": "https://example.test/unsaved"}, 201)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?savedOnly=true", nil, 200))

	// Assert
	require.Len(t, page.Data, 2)
	require.ElementsMatch(t, []string{rss.ID, manual.ID}, []string{page.Data[0].ID, page.Data[1].ID})
}

func TestFilteringByAnUnknownSourceReturnsAnEmptyArray(t *testing.T) {
	// Arrange
	router := api.New(t)
	testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": "https://example.test/a"}, 201)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+uuid.NewString(), nil, 200))

	// Assert
	require.NotNil(t, page.Data, "empty results must serialize as an array")
	require.Empty(t, page.Data)
	require.Empty(t, page.Meta.NextCursor)
}

func TestEntryPageUsesSharedPageSizeDefaultsAndBounds(t *testing.T) {
	// Arrange
	router := api.New(t)
	for i := 0; i < 11; i++ {
		testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Article", "link": fmt.Sprintf("https://example.test/%d", i)}, 201)
	}

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Len(t, page.Data, 10)
	require.Equal(t, 10, page.Meta.PageSize)
	require.NotEmpty(t, page.Meta.NextCursor)

	// Act & Assert
	for _, size := range []string{"0", "-1", "101"} {
		failure := testkit.DecodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize="+size, nil, 400))
		require.Equal(t, "VALIDATION", failure.Code)
	}
}

func TestEntriesWithoutPublicationDatesAppearLastByDefault(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	published := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": sourceID, "title": "Older news", "link": "https://example.test/old", "publishedAt": "2000-01-01T00:00:00Z",
	}, 201))
	undated := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Just added", "link": "https://example.test/new"}, 201))

	// Act: list articles.
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Len(t, page.Data, 2)
	require.Equal(t, published.ID, page.Data[0].ID)
	require.Equal(t, undated.ID, page.Data[1].ID)
}

type entryPage struct {
	Success bool
	Data    []entry
	Meta    httpx.CursorMeta
}

func decodePage(t *testing.T, response *httptest.ResponseRecorder) entryPage {
	t.Helper()
	body := testkit.Decode[entryPage](t, response)
	require.True(t, body.Success)
	require.Positive(t, body.Meta.PageSize)
	return body
}

func TestSavedEntriesAreOrderedByTheTimeTheyWereSaved(t *testing.T) {
	// Arrange
	fixture := arrangeIndependentEntryClocks(t)

	// Act
	newest := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?savedOnly=true&savedAtSort=desc", nil, 200))
	oldest := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?savedOnly=true&savedAtSort=asc", nil, 200))

	// Assert
	require.Equal(t, []string{fixture.recordedEarlier.ID, fixture.earlyPublish.ID, fixture.latePublish.ID}, idsOf(newest.Data))
	require.Equal(t, []string{fixture.latePublish.ID, fixture.earlyPublish.ID, fixture.recordedEarlier.ID}, idsOf(oldest.Data))
}

func TestSavedPaginationFollowsSavedTime(t *testing.T) {
	// Arrange
	fixture := arrangeIndependentEntryClocks(t)
	first := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?savedOnly=true&savedAtSort=desc&pageSize=2", nil, 200))
	require.Len(t, first.Data, 2)
	require.NotEmpty(t, first.Meta.NextCursor)

	// Act
	second := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?savedOnly=true&savedAtSort=desc&pageSize=2&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 200))

	// Assert
	require.Equal(t, []string{fixture.recordedEarlier.ID, fixture.earlyPublish.ID}, idsOf(first.Data))
	require.Equal(t, []string{fixture.latePublish.ID}, idsOf(second.Data))
	require.Empty(t, second.Meta.NextCursor)
	testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 400)
}

func TestTheMainFeedStaysOrderedByPublicationTime(t *testing.T) {
	// Arrange
	fixture := arrangeIndependentEntryClocks(t)

	// Act
	page := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/", nil, 200))

	// Assert
	require.Equal(t, []string{fixture.latePublish.ID, fixture.recordedEarlier.ID, fixture.earlyPublish.ID, fixture.recordedLater.ID}, idsOf(page.Data))
}

func TestSavedLinksAreOrderedByTheTimeTheyWereRecorded(t *testing.T) {
	// Arrange
	fixture := arrangeIndependentEntryClocks(t)

	// Act
	newest := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?createdAtSort=desc&sourceId="+fixture.manualID, nil, 200))
	oldest := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?createdAtSort=asc&sourceId="+fixture.manualID, nil, 200))

	// Assert
	require.Equal(t, []string{fixture.recordedLater.ID, fixture.recordedEarlier.ID}, idsOf(newest.Data))
	require.Equal(t, []string{fixture.recordedEarlier.ID, fixture.recordedLater.ID}, idsOf(oldest.Data))
}

func TestSavedLinksPaginationFollowsRecordedTime(t *testing.T) {
	// Arrange
	fixture := arrangeIndependentEntryClocks(t)
	first := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?createdAtSort=desc&sourceId="+fixture.manualID+"&pageSize=1", nil, 200))
	require.NotEmpty(t, first.Meta.NextCursor)

	// Act
	second := decodePage(t, testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?createdAtSort=desc&sourceId="+fixture.manualID+"&pageSize=1&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 200))

	// Assert
	require.Equal(t, fixture.recordedLater.ID, first.Data[0].ID)
	require.Equal(t, fixture.recordedEarlier.ID, second.Data[0].ID)
	require.Empty(t, second.Meta.NextCursor)
	testkit.Request(t, fixture.router, "GET", "/api/v1/entries/?createdAtSort=asc&sourceId="+fixture.manualID+"&cursor="+url.QueryEscape(first.Meta.NextCursor), nil, 400)
}

type clockedEntries struct {
	router                         http.Handler
	manualID                       string
	earlyPublish, latePublish      entry
	recordedLater, recordedEarlier entry
}

func arrangeIndependentEntryClocks(t *testing.T) clockedEntries {
	t.Helper()
	router, db := api.NewWithDB(t)
	sources := testkit.DecodeSuccess[[]struct {
		ID, Type string
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/?pageSize=100", nil, 200))
	var manualID string
	for _, source := range sources {
		if source.Type == "manual" {
			manualID = source.ID
		}
	}
	require.NotEmpty(t, manualID)
	sourceID := rssSource(t, router)
	earlyPublish := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Early publish", "link": "https://example.test/early"}, 201))
	latePublish := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Late publish", "link": "https://example.test/late"}, 201))
	recordedLater := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Recorded later", "link": "https://example.test/later"}, 201))
	recordedEarlier := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]string{"title": "Recorded earlier", "link": "https://example.test/earlier"}, 201))

	entryfix.SetListingClock(t, db, uuid.MustParse(earlyPublish.ID), time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), timePtr(time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)))
	entryfix.SetListingClock(t, db, uuid.MustParse(latePublish.ID), time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), timePtr(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)))
	entryfix.SetListingClock(t, db, uuid.MustParse(recordedLater.ID), time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC), nil)
	entryfix.SetListingClock(t, db, uuid.MustParse(recordedEarlier.ID), time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), timePtr(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)))
	return clockedEntries{router: router, manualID: manualID, earlyPublish: earlyPublish, latePublish: latePublish, recordedLater: recordedLater, recordedEarlier: recordedEarlier}
}

func timePtr(value time.Time) *time.Time { return &value }

func idsOf(entries []entry) []string {
	ids := make([]string, 0, len(entries))
	for _, item := range entries {
		ids = append(ids, item.ID)
	}
	return ids
}

func TestOldestFirstPaginationAndCursorDirection(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	var ids []string
	for i := 0; i < 3; i++ {
		article := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "News", "link": fmt.Sprintf("https://example.test/oldest-%d", i), "publishedAt": "2025-01-01T00:00:00Z"}, 201))
		ids = append(ids, article.ID)
	}
	sort.Strings(ids)

	// Act
	first := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=2&publishedAtSort=asc", nil, 200))

	// Assert
	require.Len(t, first.Data, 2)
	require.Equal(t, ids[:2], []string{first.Data[0].ID, first.Data[1].ID})
	require.NotEmpty(t, first.Meta.NextCursor)

	// Act
	cursor := url.QueryEscape(first.Meta.NextCursor)
	second := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?pageSize=2&publishedAtSort=asc&cursor="+cursor, nil, 200))

	// Assert
	require.Len(t, second.Data, 1)
	require.Equal(t, ids[2], second.Data[0].ID)

	// Act & Assert
	testkit.Request(t, router, "GET", "/api/v1/entries/?publishedAtSort=desc&cursor="+cursor, nil, 400)
	testkit.Request(t, router, "GET", "/api/v1/entries/?publishedAtSort=invalid", nil, 400)
}

func TestMultipleSortFieldsContinueAcrossNulls(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	makeEntry := func(name, published string) entry {
		body := map[string]string{"sourceId": sourceID, "title": name, "link": "https://example.test/" + name}
		if published != "" {
			body["publishedAt"] = published
		}
		return testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", body, 201))
	}
	a := makeEntry("a", "2025-01-01T00:00:00Z")
	b := makeEntry("b", "2025-01-01T00:00:00Z")
	c := makeEntry("c", "")
	testkit.Request(t, router, "POST", "/api/v1/entries/"+b.ID+"/save", nil, 200)
	query := "/api/v1/entries/?pageSize=1&publishedAtSort=desc&savedAtSort=asc"

	// Act
	var got []string
	for {
		page := decodePage(t, testkit.Request(t, router, "GET", query, nil, 200))
		require.Len(t, page.Data, 1)
		got = append(got, page.Data[0].ID)
		if page.Meta.NextCursor == "" {
			break
		}
		query = "/api/v1/entries/?pageSize=1&publishedAtSort=desc&savedAtSort=asc&cursor=" + url.QueryEscape(page.Meta.NextCursor)
	}

	// Assert
	require.Equal(t, []string{b.ID, a.ID, c.ID}, got)
}

func TestLinklessEntriesCoexistAndCanBeRead(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	var ids []string
	for _, link := range []any{nil, "", "  "} {
		body := map[string]any{"sourceId": sourceID, "title": "Linkless", "link": link}

		// Act
		got := testkit.DecodeSuccess[struct {
			ID   string
			Link *string
		}](t, testkit.Request(t, router, "POST", "/api/v1/entries/", body, 201))

		// Assert
		require.Nil(t, got.Link)
		ids = append(ids, got.ID)

		// Act
		read := testkit.DecodeSuccess[struct{ Link *string }](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+got.ID, nil, 200))

		// Assert
		require.Nil(t, read.Link)
	}
	// Assert
	require.Len(t, map[string]bool{ids[0]: true, ids[1]: true, ids[2]: true}, 3)

	// Act
	manual := testkit.DecodeSuccess[struct{ Link *string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{"title": "Manual", "link": "  "}, 201))

	// Assert
	require.Nil(t, manual.Link)

	// Act
	linked := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{"title": "Linked", "link": "  https://example.test/trim  "}, 201))

	// Assert
	require.Equal(t, "https://example.test/trim", linked.Link)
}

func TestMissingLinksCreateIndependentEntriesAtBothRecordingEndpoints(t *testing.T) {
	// Arrange
	for _, endpoint := range []string{"/api/v1/entries/", "/api/v1/entries/save-link"} {
		t.Run(endpoint, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			sourceID := rssSource(t, router)
			var ids []string
			for _, value := range []any{"omitted", nil, "", "  \t "} {
				body := map[string]any{"title": "Note", "sourceId": sourceID}
				if value != "omitted" {
					body["link"] = value
				}

				// Act
				got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", endpoint, body, 201))

				// Assert
				require.Empty(t, got.Link)
				require.NotContains(t, ids, got.ID)
				ids = append(ids, got.ID)
			}
		})
	}
}

func TestLinkComparisonTrimsWhitespaceButPreservesQueryStrings(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := rssSource(t, router)
	record := func(link string, status int) entry {
		return testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": sourceID, "title": "Article", "link": link}, status))
	}

	// Act
	first := record("  https://example.test/a?version=1  ", 201)
	same := record("https://example.test/a?version=1", 200)
	different := record("https://example.test/a?version=2", 201)

	// Assert
	require.Equal(t, first.ID, same.ID)
	require.NotEqual(t, first.ID, different.ID)
	require.Equal(t, "https://example.test/a?version=1", first.Link)
}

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
