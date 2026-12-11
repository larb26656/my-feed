package http_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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
