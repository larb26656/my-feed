package http_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/pagemeta"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestBookmarkLinkCreatesASavedEntryFromThePage(t *testing.T) {
	// Arrange
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<!doctype html><html><head>
			<meta property="og:title" content="Fetched headline">
			<meta property="og:description" content="Fetched summary">
			<meta property="og:image" content="https://cdn.example.test/cover.png">
			<meta property="article:published_time" content="2024-05-06T07:08:09Z">
			<title>Ignored</title>
		</head></html>`)
	}))
	t.Cleanup(srv.Close)
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))
	manualID := manualSourceID(t, router)

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": srv.URL + "/article"}, 201))

	// Assert
	require.Equal(t, manualID, created.SourceID)
	require.Equal(t, "Fetched headline", created.Title)
	require.Equal(t, srv.URL+"/article", created.Link)
	require.Equal(t, "Fetched summary", created.Description)
	require.Equal(t, "https://cdn.example.test/cover.png", *created.Thumbnail)
	require.NotNil(t, created.PublishedAt)
	require.Contains(t, *created.PublishedAt, "2024-05-06T07:08:09Z")
	require.NotNil(t, created.SavedAt)
	require.Nil(t, created.ReadAt)
}

func TestBookmarkLinkUsesTheLinkAsTitleWhenTheFetchFails(t *testing.T) {
	// Arrange
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})}))
	manualID := manualSourceID(t, router)
	link := "https://example.test/down"

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": link}, 201))

	// Assert
	require.Equal(t, manualID, created.SourceID)
	require.Equal(t, link, created.Title)
	require.Equal(t, link, created.Link)
	require.Empty(t, created.Description)
	require.Nil(t, created.Thumbnail)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkRefreshesADuplicateOnSavedLinks(t *testing.T) {
	// Arrange
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title := "First headline"
		if n.Add(1) > 1 {
			title = "Second headline"
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><head><meta property="og:title" content="`+title+`"></head></html>`)
	}))
	t.Cleanup(srv.Close)
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))
	link := srv.URL + "/article"

	// Act
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": link}, 201))
	second := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": link}, 200))

	// Assert
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, first.SourceID, second.SourceID)
	require.Equal(t, "First headline", first.Title)
	require.Equal(t, "Second headline", second.Title)
	require.NotNil(t, first.SavedAt)
	require.NotNil(t, second.SavedAt)
}

func TestBookmarkLinkMarksAnotherSourcesEntrySavedWithoutMovingIt(t *testing.T) {
	// Arrange
	var fetched atomic.Bool
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	sourceID := rssSource(t, router)
	link := "https://example.test/owned"
	original := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": sourceID, "title": "Original", "link": link, "description": "From the feed",
	}, 201))
	require.Nil(t, original.SavedAt)

	// Act
	bookmarked := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": link}, 200))

	// Assert
	require.Equal(t, original.ID, bookmarked.ID)
	require.Equal(t, sourceID, bookmarked.SourceID)
	require.Equal(t, "Original", bookmarked.Title)
	require.Equal(t, "From the feed", bookmarked.Description)
	require.NotNil(t, bookmarked.SavedAt)
	require.False(t, fetched.Load())
}

func TestBookmarkLinkRejectsANonHTTPLink(t *testing.T) {
	// Arrange
	var fetched atomic.Bool
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{"link": "ftp://example.com/a"}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
	require.Contains(t, failure.Message, "http or https")
	require.False(t, fetched.Load())
}

func TestBookmarkLinkUsesACallerTitleAndKeepsTheFetchedDescription(t *testing.T) {
	// Arrange
	srv := pageServer(t, "Fetched headline", "Fetched summary")
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": srv.URL + "/article", "title": "  Caller title  ",
	}, 201))

	// Assert
	require.Equal(t, "Caller title", created.Title)
	require.Equal(t, "Fetched summary", created.Description)
	require.Equal(t, "https://cdn.example.test/cover.png", *created.Thumbnail)
	require.NotNil(t, created.PublishedAt)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkUsesACallerDescriptionAndKeepsTheFetchedTitle(t *testing.T) {
	// Arrange
	srv := pageServer(t, "Fetched headline", "Fetched summary")
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": srv.URL + "/article", "description": " Caller summary ",
	}, 201))

	// Assert
	require.Equal(t, "Fetched headline", created.Title)
	require.Equal(t, "Caller summary", created.Description)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkUsesCallerTitleAndDescriptionTogether(t *testing.T) {
	// Arrange
	srv := pageServer(t, "Fetched headline", "Fetched summary")
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": srv.URL + "/article", "title": "Caller title", "description": "Caller summary",
	}, 201))

	// Assert
	require.Equal(t, "Caller title", created.Title)
	require.Equal(t, "Caller summary", created.Description)
	require.Equal(t, "https://cdn.example.test/cover.png", *created.Thumbnail)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkTreatsABlankOverrideAsOmitted(t *testing.T) {
	// Arrange
	srv := pageServer(t, "Fetched headline", "Fetched summary")
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": srv.URL + "/article", "title": "   ", "description": "  ", "sourceId": "",
	}, 201))

	// Assert
	require.Equal(t, "Fetched headline", created.Title)
	require.Equal(t, "Fetched summary", created.Description)
}

func TestBookmarkLinkKeepsCallerTextWhenTheFetchFails(t *testing.T) {
	// Arrange
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})}))
	link := "https://example.test/down"

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": link, "title": "Caller title", "description": "Caller summary",
	}, 201))

	// Assert
	require.Equal(t, "Caller title", created.Title)
	require.Equal(t, "Caller summary", created.Description)
	require.Nil(t, created.Thumbnail)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkRejectsOverridesOutsideTheEntryLimits(t *testing.T) {
	link := "https://example.test/article"
	cases := []struct {
		name  string
		body  map[string]string
		field string
		rule  string
	}{
		{name: "short title", body: map[string]string{"link": link, "title": "ab"}, field: "Title", rule: "min"},
		{name: "padded short title", body: map[string]string{"link": link, "title": "  ab  "}, field: "Title", rule: "min"},
		{name: "long title", body: map[string]string{"link": link, "title": strings.Repeat("a", 256)}, field: "Title", rule: "max"},
		{name: "long description", body: map[string]string{"link": link, "description": strings.Repeat("a", 1001)}, field: "Description", rule: "max"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			var fetched atomic.Bool
			router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				fetched.Store(true)
				return nil, errors.New("should not fetch")
			})}))

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", tc.body, 400))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
			detail, err := json.Marshal(failure.Detail)
			require.NoError(t, err)
			require.Contains(t, string(detail), `"field":"`+tc.field+`"`)
			require.Contains(t, string(detail), `"rule":"`+tc.rule+`"`)
			require.False(t, fetched.Load())
		})
	}
}

func TestBookmarkLinkRecordsANewEntryOnTheRequestedPushSource(t *testing.T) {
	// Arrange
	srv := pageServer(t, "Fetched headline", "Fetched summary")
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))
	pushID := createPushSource(t, router, "Daily briefing")

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": srv.URL + "/article", "sourceId": pushID, "title": "Caller title",
	}, 201))

	// Assert
	require.Equal(t, pushID, created.SourceID)
	require.Equal(t, "Caller title", created.Title)
	require.Equal(t, "Fetched summary", created.Description)
	require.Equal(t, "https://cdn.example.test/cover.png", *created.Thumbnail)
	require.NotNil(t, created.SavedAt)
}

func TestBookmarkLinkRefreshesAnEntryAlreadyOnTheTargetPushSource(t *testing.T) {
	// Arrange
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		title := "First headline"
		if n.Add(1) > 1 {
			title = "Second headline"
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><head><meta property="og:title" content="`+title+`"></head></html>`)
	}))
	t.Cleanup(srv.Close)
	router := api.NewWithPageMetadata(t, pagemeta.New(srv.Client()))
	pushID := createPushSource(t, router, "Daily briefing")
	link := srv.URL + "/article"

	// Act
	first := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": link, "sourceId": pushID,
	}, 201))
	second := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": link, "sourceId": pushID, "description": "Caller summary",
	}, 200))

	// Assert
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, pushID, second.SourceID)
	require.Equal(t, "Second headline", second.Title)
	require.Equal(t, "Caller summary", second.Description)
	require.NotNil(t, second.SavedAt)
}

func TestBookmarkLinkLeavesAnotherSourceUntouchedWhenAPushSourceIsRequested(t *testing.T) {
	// Arrange
	var fetched atomic.Bool
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	pushID := createPushSource(t, router, "Daily briefing")
	rssID := rssSource(t, router)
	link := "https://example.test/owned"
	original := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": rssID, "title": "Original", "link": link, "description": "From the feed",
	}, 201))

	// Act
	bookmarked := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", map[string]string{
		"link": link, "sourceId": pushID, "title": "Caller title",
	}, 200))

	// Assert
	require.Equal(t, original.ID, bookmarked.ID)
	require.Equal(t, rssID, bookmarked.SourceID)
	require.Equal(t, "Original", bookmarked.Title)
	require.Equal(t, "From the feed", bookmarked.Description)
	require.NotNil(t, bookmarked.SavedAt)
	require.False(t, fetched.Load())
}

func TestBookmarkLinkRejectsASourceThatCannotAcceptABookmark(t *testing.T) {
	// Arrange
	router := api.NewWithPageMetadata(t, pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("should not fetch")
	})}))
	pushID := createPushSource(t, router, "Workflow")
	rssID := rssSource(t, router)
	manualID := manualSourceID(t, router)
	testkit.Request(t, router, "POST", "/api/v1/sources/"+pushID+"/deactivate", nil, 200)
	link := "https://example.test/rejected"

	cases := []struct {
		name   string
		body   map[string]string
		status int
		code   string
	}{
		{name: "missing", body: map[string]string{"link": link, "sourceId": "00000000-0000-4000-8000-000000000099"}, status: 404, code: "NOT_FOUND"},
		{name: "inactive push", body: map[string]string{"link": link, "sourceId": pushID}, status: 409, code: "SOURCE_DEACTIVATED"},
		{name: "rss", body: map[string]string{"link": link, "sourceId": rssID}, status: 400, code: "VALIDATION"},
		{name: "manual", body: map[string]string{"link": link, "sourceId": manualID}, status: 400, code: "VALIDATION"},
		{name: "not a uuid", body: map[string]string{"link": link, "sourceId": "not-a-uuid"}, status: 400, code: "VALIDATION"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/bookmark-link", tc.body, tc.status))
			// Assert
			require.Equal(t, tc.code, failure.Code)
		})
	}
}

func pageServer(t *testing.T, title, description string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<html><head>
			<meta property="og:title" content="`+title+`">
			<meta property="og:description" content="`+description+`">
			<meta property="og:image" content="https://cdn.example.test/cover.png">
			<meta property="article:published_time" content="2024-05-06T07:08:09Z">
		</head></html>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func manualSourceID(t *testing.T, router http.Handler) string {
	t.Helper()
	sources := testkit.DecodeSuccess[[]struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	for _, src := range sources {
		if src.Type == "manual" {
			return src.ID
		}
	}
	t.Fatal("Saved links source not found")
	return ""
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
