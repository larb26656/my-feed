package pagemeta

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/outbound"
	"github.com/stretchr/testify/require"
)

func TestParseHeadUsesOpenGraphMetadata(t *testing.T) {
	// Arrange
	body := `<!doctype html><html><head>
		<title>Document title</title>
		<meta property="og:title" content="  OG Title  ">
		<meta property="og:description" content=" OG Description ">
		<meta property="og:image" content="https://cdn.example.com/og.png">
		<meta property="article:published_time" content="2024-05-06T07:08:09+02:00">
		<meta name="twitter:title" content="Twitter Title">
		<meta name="twitter:description" content="Twitter Description">
		<meta name="description" content="Meta Description">
	</head><body><h1>Ignored</h1></body></html>`
	page, err := url.Parse("https://news.example/posts/1")
	require.NoError(t, err)

	// Act
	meta := parseHead([]byte(body), page, page.String())

	// Assert
	require.Equal(t, "OG Title", meta.Title)
	require.Equal(t, "OG Description", meta.Description)
	require.Equal(t, "https://cdn.example.com/og.png", *meta.Thumbnail)
	require.Equal(t, time.Date(2024, 5, 6, 5, 8, 9, 0, time.UTC), *meta.PublishedAt)
}

func TestParseHeadDecodesHTMLEntitiesInOpenGraphTitle(t *testing.T) {
	// Arrange
	body := `<html><head><meta property="og:title" content="Tom &amp; Jerry"></head></html>`
	page := mustURL(t, "https://example.com/cartoon")

	// Act
	meta := parseHead([]byte(body), page, page.String())

	// Assert
	require.Equal(t, "Tom & Jerry", meta.Title)
}

func TestParseHeadFallsBackThroughTwitterAndDocumentTitle(t *testing.T) {
	page := mustURL(t, "https://example.com/article")
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "short open graph title uses twitter",
			body: `<html><head>
				<meta property="og:title" content="No">
				<meta name="twitter:title" content="Twitter headline">
				<title>Document title</title>
			</head></html>`,
			want: "Twitter headline",
		},
		{
			name: "missing social titles use the document title",
			body: `<html><head><title>  Document title  </title></head></html>`,
			want: "Document title",
		},
		{
			name: "blank open graph title uses the document title",
			body: `<html><head>
				<meta property="og:title" content="   ">
				<title>Padded title</title>
			</head></html>`,
			want: "Padded title",
		},
		{
			name: "titles shorter than three characters use the link",
			body: `<html><head>
				<meta property="og:title" content="A">
				<meta name="twitter:title" content="B">
				<title>C</title>
			</head></html>`,
			want: page.String(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			meta := parseHead([]byte(tc.body), page, page.String())

			// Assert
			require.Equal(t, tc.want, meta.Title)
		})
	}
}

func TestParseHeadFallsBackThroughDescriptionSources(t *testing.T) {
	page := mustURL(t, "https://example.com/article")
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "open graph description wins",
			body: `<html><head>
				<meta property="og:description" content="From Open Graph">
				<meta name="twitter:description" content="From Twitter">
				<meta name="description" content="From meta">
			</head></html>`,
			want: "From Open Graph",
		},
		{
			name: "twitter description",
			body: `<html><head><meta property="twitter:description" content="From Twitter"></head></html>`,
			want: "From Twitter",
		},
		{
			name: "meta description",
			body: `<html><head><meta name="description" content="  From meta  "></head></html>`,
			want: "From meta",
		},
		{
			name: "missing description",
			body: `<html><head><title>Only a title here</title></head></html>`,
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			meta := parseHead([]byte(tc.body), page, page.String())

			// Assert
			require.Equal(t, tc.want, meta.Description)
		})
	}
}

func TestParseHeadResolvesThumbnailsAndSkipsUnsafeValues(t *testing.T) {
	page := mustURL(t, "https://news.example/posts/1")
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "root relative open graph image",
			body: `<html><head><meta property="og:image" content="/images/cover.png"></head></html>`,
			want: "https://news.example/images/cover.png",
		},
		{
			name: "protocol relative image",
			body: `<html><head><meta property="og:image" content="//cdn.example.com/a.png"></head></html>`,
			want: "https://cdn.example.com/a.png",
		},
		{
			name: "http image",
			body: `<html><head><meta property="og:image" content="http://cdn.example.com/a.png"></head></html>`,
			want: "http://cdn.example.com/a.png",
		},
		{
			name: "unsafe open graph image falls through to twitter",
			body: `<html><head>
				<meta property="og:image" content="javascript:alert(1)">
				<meta name="twitter:image" content="https://cdn.example.com/twitter.png">
			</head></html>`,
			want: "https://cdn.example.com/twitter.png",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			meta := parseHead([]byte(tc.body), page, page.String())

			// Assert
			require.NotNil(t, meta.Thumbnail)
			require.Equal(t, tc.want, *meta.Thumbnail)
		})
	}

	// Act: a data URL is not an http(s) thumbnail.
	meta := parseHead([]byte(`<html><head><meta property="og:image" content="data:image/png;base64,aaaa"></head></html>`), page, page.String())

	// Assert
	require.Nil(t, meta.Thumbnail)
}

func TestParseHeadTruncatesLongTitleAndDescriptionOnRuneBoundaries(t *testing.T) {
	// Arrange
	page := mustURL(t, "https://example.com/long")
	body := `<html><head>
		<meta property="og:title" content="` + strings.Repeat("界", 256) + `">
		<meta property="og:description" content="` + strings.Repeat("你", 1001) + `">
	</head></html>`

	// Act
	meta := parseHead([]byte(body), page, page.String())

	// Assert
	require.Equal(t, strings.Repeat("界", 255), meta.Title)
	require.Equal(t, 255, utf8.RuneCountInString(meta.Title))
	require.True(t, utf8.ValidString(meta.Title))
	require.Equal(t, strings.Repeat("你", 1000), meta.Description)
	require.Equal(t, 1000, utf8.RuneCountInString(meta.Description))
}

func TestParseHeadUsesTheLinkWhenTagsAreMissing(t *testing.T) {
	// Arrange
	link := "https://example.com/" + strings.Repeat("a", 300)
	page := mustURL(t, "https://example.com/missing")

	// Act
	meta := parseHead([]byte(`<html><head></head><body><p>No metadata</p></body></html>`), page, link)

	// Assert
	require.Equal(t, truncateRunes(link, maxTitleRunes), meta.Title)
	require.Equal(t, 255, utf8.RuneCountInString(meta.Title))
	require.Empty(t, meta.Description)
	require.Nil(t, meta.Thumbnail)
	require.Nil(t, meta.PublishedAt)
}

func TestParseHeadIgnoresUnparseablePublicationTime(t *testing.T) {
	// Arrange
	page := mustURL(t, "https://example.com/when")
	body := `<html><head>
		<title>Dated badly</title>
		<meta property="article:published_time" content="yesterday">
	</head></html>`

	// Act
	meta := parseHead([]byte(body), page, page.String())

	// Assert
	require.Equal(t, "Dated badly", meta.Title)
	require.Nil(t, meta.PublishedAt)

	// Act: a date-only value is midnight UTC.
	dated := parseHead([]byte(`<html><head><title>Date only title</title><meta property="article:published_time" content="2024-05-06"></head></html>`), page, page.String())

	// Assert
	require.Equal(t, time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC), *dated.PublishedAt)
}

func TestFetchReadsHTMLAndFallsBackWhenThePageIsNotUsable(t *testing.T) {
	link := "https://example.com/article"
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
		wantTitle   string
		resolved    bool
	}{
		{
			name:        "html with charset",
			status:      http.StatusOK,
			contentType: "text/html; charset=utf-8",
			body:        `<html><head><meta property="og:title" content="Fetched title"></head></html>`,
			wantTitle:   "Fetched title",
			resolved:    true,
		},
		{
			name:        "xhtml",
			status:      http.StatusOK,
			contentType: "application/xhtml+xml",
			body:        `<html><head><title>XHTML title</title></head></html>`,
			wantTitle:   "XHTML title",
			resolved:    true,
		},
		{
			name:        "json is not html",
			status:      http.StatusOK,
			contentType: "application/json",
			body:        `<html><head><title>Should be ignored</title></head></html>`,
			wantTitle:   link,
		},
		{
			name:        "missing content type",
			status:      http.StatusOK,
			contentType: "",
			body:        `<html><head><title>Should be ignored</title></head></html>`,
			wantTitle:   link,
		},
		{
			name:        "bot block",
			status:      http.StatusForbidden,
			contentType: "text/html",
			body:        `<html><head><title>Access denied</title></head></html>`,
			wantTitle:   link,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			f := New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				header := http.Header{}
				if tc.contentType != "" {
					header.Set("Content-Type", tc.contentType)
				}
				return &http.Response{
					StatusCode: tc.status,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(tc.body)),
					Proto:      "HTTP/1.1",
				}, nil
			})})

			// Act
			meta, err := f.Fetch(context.Background(), link)

			// Assert
			require.NoError(t, err)
			require.Equal(t, tc.resolved, meta.Resolved)
			require.Equal(t, tc.wantTitle, meta.Title)
			if !tc.resolved {
				require.Empty(t, meta.Description)
				require.Nil(t, meta.Thumbnail)
				require.Nil(t, meta.PublishedAt)
			}
		})
	}
}

func TestFetchFallsBackWhenTheRequestFails(t *testing.T) {
	// Arrange
	f := New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})})

	// Act
	meta, err := f.Fetch(context.Background(), "https://example.com/down")

	// Assert
	require.NoError(t, err)
	require.False(t, meta.Resolved)
	require.Equal(t, "https://example.com/down", meta.Title)
	require.Empty(t, meta.Description)
	require.Nil(t, meta.Thumbnail)
}

func TestFetchTimeoutFallsBackToTheLink(t *testing.T) {
	// Arrange
	f := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	})})
	f.timeout = 20 * time.Millisecond

	// Act
	started := time.Now()
	meta, err := f.Fetch(context.Background(), "https://example.com/slow")

	// Assert
	require.NoError(t, err)
	require.False(t, meta.Resolved)
	require.Equal(t, "https://example.com/slow", meta.Title)
	require.Less(t, time.Since(started), 5*time.Second)
}

func TestFetchRejectsInvalidLinksWithoutRequesting(t *testing.T) {
	cases := []string{"", "   ", "notaurl", "ftp://example.com/a", "javascript:alert(1)", "http://", "/relative", "https://"}
	for _, link := range cases {
		t.Run(link, func(t *testing.T) {
			// Arrange
			var called atomic.Bool
			f := New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				called.Store(true)
				return nil, errors.New("should not fetch")
			})})

			// Act
			meta, err := f.Fetch(context.Background(), link)

			// Assert
			require.Error(t, err)
			var appErr *apperr.AppError
			require.ErrorAs(t, err, &appErr)
			require.Equal(t, "VALIDATION", appErr.Code)
			require.Contains(t, appErr.Message, "http or https")
			require.Empty(t, meta.Title)
			require.False(t, called.Load())
		})
	}
}

func TestFetchTrimsTheLinkBeforeRequesting(t *testing.T) {
	// Arrange
	var got string
	f := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/html"}},
			Body:       io.NopCloser(strings.NewReader(`<html><head><title>Trimmed</title></head></html>`)),
			Proto:      "HTTP/1.1",
		}, nil
	})})

	// Act
	meta, err := f.Fetch(context.Background(), "  https://example.com/a  ")

	// Assert
	require.NoError(t, err)
	require.Equal(t, "https://example.com/a", got)
	require.Equal(t, "Trimmed", meta.Title)
	require.True(t, meta.Resolved)
}

func TestFetchResolvesRelativeImageAgainstTheFinalURL(t *testing.T) {
	// Arrange
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/landing/", http.StatusFound)
	})
	mux.HandleFunc("/landing/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<!doctype html><html><head>
			<meta property="og:title" content="Landed">
			<meta property="og:image" content="images/cover.png">
		</head></html>`)
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	// Act
	meta, err := New(srv.Client()).Fetch(context.Background(), srv.URL+"/start")

	// Assert: the image resolves against the post-redirect URL, not /start.
	require.NoError(t, err)
	require.True(t, meta.Resolved)
	require.Equal(t, "Landed", meta.Title)
	require.Equal(t, srv.URL+"/landing/images/cover.png", *meta.Thumbnail)
}

func TestGuardedClientFallsBackWhenDestinationIsNotPublic(t *testing.T) {
	// Arrange
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><head><title>Secret</title></head></html>`)
	}))
	t.Cleanup(srv.Close)

	// Act
	meta, err := New(outbound.NewClient(&http.Client{Timeout: time.Second})).Fetch(context.Background(), srv.URL+"/private")

	// Assert
	require.NoError(t, err)
	require.False(t, meta.Resolved)
	require.Equal(t, srv.URL+"/private", meta.Title)
	require.Zero(t, hits.Load())

	// Act: the default client is guarded the same way.
	fallback, err := New(nil).Fetch(context.Background(), srv.URL+"/default")

	// Assert
	require.NoError(t, err)
	require.False(t, fallback.Resolved)
	require.Equal(t, srv.URL+"/default", fallback.Title)
	require.Zero(t, hits.Load())
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	require.NoError(t, err)
	return parsed
}
