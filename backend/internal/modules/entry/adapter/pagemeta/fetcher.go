// Package pagemeta fetches Open Graph and HTML metadata for bookmarking a link.
package pagemeta

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/outbound"
)

const (
	requestTimeout = 15 * time.Second
	maxBodyBytes   = 2 << 20
)

// Fetcher downloads an HTML page and reads bookmark metadata from its head.
// A nil client uses outbound.NewClient so untrusted URLs cannot reach loopback
// or private addresses. Callers that already hold a guarded client should pass it.
type Fetcher struct {
	client  *http.Client
	timeout time.Duration
	limit   int64
}

var _ service.PageMetadataReader = (*Fetcher)(nil)

// New returns a fetcher. A nil client is replaced with an SSRF-guarded client
// whose overall timeout is requestTimeout. An injected client is used as-is so
// tests can serve local pages; production passes outbound.NewClient.
func New(client *http.Client) *Fetcher {
	if client == nil {
		client = outbound.NewClient(&http.Client{Timeout: requestTimeout})
	}
	return &Fetcher{client: client, timeout: requestTimeout, limit: maxBodyBytes}
}

// Fetch reads metadata for link.
// An invalid or non-http(s) link returns a validation error.
// Network errors, timeouts, non-2xx statuses (including bot blocks), and
// non-HTML responses return fallback metadata and a nil error. The fallback
// title is the link, truncated to the Entry title limit.
func (f *Fetcher) Fetch(ctx context.Context, link string) (service.PageMetadata, error) {
	link, err := service.NormalizeBookmarkLink(link)
	if err != nil {
		return service.PageMetadata{}, err
	}
	fallback := service.PageMetadata{Title: truncateRunes(link, maxTitleRunes)}
	if f == nil || f.client == nil {
		return fallback, nil
	}
	meta, ok := f.fetchPage(ctx, link)
	if !ok {
		return fallback, nil
	}
	return meta, nil
}

func (f *Fetcher) fetchPage(ctx context.Context, link string) (service.PageMetadata, bool) {
	timeout := f.timeout
	if timeout <= 0 {
		timeout = requestTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return service.PageMetadata{}, false
	}
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	req.Header.Set("User-Agent", "my-feed")

	res, err := f.client.Do(req)
	if err != nil || res == nil || res.Body == nil {
		return service.PageMetadata{}, false
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < http.StatusOK || res.StatusCode >= 300 || !isHTML(res.Header.Get("Content-Type")) {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, f.limit))
		return service.PageMetadata{}, false
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, f.limit))
	if err != nil {
		return service.PageMetadata{}, false
	}
	var pageURL *url.URL
	if res.Request != nil {
		pageURL = res.Request.URL
	}
	if pageURL == nil {
		pageURL, err = url.Parse(link)
		if err != nil {
			return service.PageMetadata{}, false
		}
	}
	parsed := parseHead(body, pageURL, link)
	return service.PageMetadata{
		Title:       parsed.Title,
		Description: parsed.Description,
		Thumbnail:   parsed.Thumbnail,
		PublishedAt: parsed.PublishedAt,
		Resolved:    true,
	}, true
}

func isHTML(header string) bool {
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	switch strings.ToLower(mediaType) {
	case "text/html", "application/xhtml+xml":
		return true
	default:
		return false
	}
}
