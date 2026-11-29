package http_test

import (
	"testing"

	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestStoriesShowRecentActiveSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": "Recent", "type": "rss", "config": map[string]any{"url": "https://example.test/recent"}}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source.ID, "title": "New"}, 201)
	// Act
	stories := testkit.DecodeSuccess[[]struct {
		ID   string
		Name string
	}](t, testkit.Request(t, router, "GET", "/api/v1/source-stories", nil, 200))
	// Assert
	require.Len(t, stories, 1)
	require.Equal(t, source.ID, stories[0].ID)
	require.Equal(t, "Recent", stories[0].Name)
}

func TestStoriesExcludeExpiredAndDeactivatedSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	create := func(name string) string {
		src := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": name, "type": "rss", "config": map[string]any{"url": "https://example.test/" + name}}, 201))
		return src.ID
	}
	recent, old, inactive := create("recent"), create("old"), create("inactive")
	for _, id := range []string{recent, inactive} {
		testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": id, "title": "New"}, 201)
	}
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": old, "title": "Old", "publishedAt": "2020-01-01T00:00:00Z"}, 201)
	testkit.Request(t, router, "POST", "/api/v1/sources/"+inactive+"/deactivate", nil, 200)
	// Act
	stories := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/source-stories", nil, 200))
	// Assert
	require.Len(t, stories, 1)
	require.Equal(t, recent, stories[0].ID)
}
