//go:build integration
// +build integration

package http_test

import (
	"encoding/base64"
	"fmt"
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

func TestAcknowledgingSourceFeedSnapshotHidesStoryUntilNewArrival(t *testing.T) {
	// Arrange
	router := api.New(t)
	source := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": "Recent", "type": "rss", "config": map[string]any{"url": "https://example.test/recent"}}, 201))
	first := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source.ID, "title": "First"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/"+first.ID+"/read", nil, 200)
	testkit.Request(t, router, "POST", "/api/v1/entries/"+first.ID+"/save", nil, 200)
	for i := 0; i < 11; i++ {
		testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source.ID, "title": "More"}, 201)
	}
	before := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/source-stories", nil, 200))
	require.Len(t, before, 1)
	type pageResponse struct {
		Meta struct {
			Watermark  string `json:"watermark"`
			NextCursor string `json:"nextCursor"`
		} `json:"meta"`
	}
	page := testkit.Decode[pageResponse](t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+source.ID, nil, 200))
	require.NotEmpty(t, page.Meta.Watermark)
	require.NotEmpty(t, page.Meta.NextCursor)
	// Act
	testkit.Request(t, router, "POST", "/api/v1/source-stories/"+source.ID+"/seen", map[string]string{"watermark": page.Meta.Watermark}, 200)
	// Assert
	after := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/source-stories", nil, 200))
	require.Empty(t, after)
	entry := testkit.DecodeSuccess[struct{ ReadAt, SavedAt *string }](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+first.ID, nil, 200))
	require.NotNil(t, entry.ReadAt)
	require.NotNil(t, entry.SavedAt)
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source.ID, "title": "Later"}, 201)
	later := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/source-stories", nil, 200))
	require.Len(t, later, 1)
}

func TestAcknowledgmentRejectsWatermarksOutsideIssuedSnapshot(t *testing.T) {
	// Arrange
	router := api.New(t)
	createSource := func(name string) string {
		source := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": name, "type": "rss", "config": map[string]any{"url": "https://example.test/" + name}}, 201))
		testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": source.ID, "title": "Entry"}, 201)
		return source.ID
	}
	first := createSource("first")
	second := createSource("second")
	page := testkit.Decode[struct {
		Meta struct{ Watermark string }
	}](t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+first, nil, 200))
	require.NotEmpty(t, page.Meta.Watermark)
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sourceId":%q,"boundary":1}`, first)))

	for _, tc := range []struct{ name, sourceID, token string }{
		{"unsigned boundary", first, unsigned},
		{"signed for another Source", second, page.Meta.Watermark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			response := testkit.Request(t, router, "POST", "/api/v1/source-stories/"+tc.sourceID+"/seen", map[string]string{"watermark": tc.token}, 400)

			// Assert
			body := testkit.Decode[struct {
				Error struct{ Code, Message string }
			}](t, response)
			require.Equal(t, "VALIDATION", body.Error.Code)
			require.Equal(t, "invalid Source watermark", body.Error.Message)
		})
	}
}
