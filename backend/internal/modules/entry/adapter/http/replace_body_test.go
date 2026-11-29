package http_test

import (
	"testing"

	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestReplacingEntryBodyMakesRevisedMarkdownReadable(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Reports")
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Report", "description": "Short", "body": "# Original",
		"link": "https://example.test/report",
	}, 201))

	// Act
	updated := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "PUT", "/api/v1/entries/"+created.Entry.ID+"/body", map[string]any{
		"body": "## Revised\n\nNew content.",
	}, 200))

	// Assert
	require.NotNil(t, updated.Body)
	require.Equal(t, "## Revised\n\nNew content.", *updated.Body)

	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+created.Entry.ID, nil, 200))
	require.NotNil(t, got.Body)
	require.Equal(t, "## Revised\n\nNew content.", *got.Body)
}

func TestReplacingEntryBodyPreservesIdentityAndReaderState(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Preserve")
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId":    sourceID,
		"title":       "Keep title",
		"description": "Keep description",
		"link":        "https://example.test/keep",
		"body":        "# Before",
	}, 201))

	read := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/"+created.Entry.ID+"/read", nil, 200))
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/"+created.Entry.ID+"/save", nil, 200))
	require.NotNil(t, read.ReadAt)
	require.NotNil(t, saved.SavedAt)

	// Act
	updated := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "PUT", "/api/v1/entries/"+created.Entry.ID+"/body", map[string]any{
		"body": "# After",
	}, 200))

	// Assert
	require.Equal(t, created.Entry.ID, updated.ID)
	require.Equal(t, sourceID, updated.SourceID)
	require.Equal(t, "Keep title", updated.Title)
	require.Equal(t, "https://example.test/keep", updated.Link)
	require.Equal(t, "Keep description", updated.Description)
	require.Equal(t, created.Entry.CreatedAt, updated.CreatedAt)
	require.Equal(t, *read.ReadAt, *updated.ReadAt)
	require.Equal(t, *saved.SavedAt, *updated.SavedAt)
	require.NotNil(t, updated.Body)
	require.Equal(t, "# After", *updated.Body)
}

func TestReplacingEntryBodyWorksForAnySource(t *testing.T) {
	// Arrange
	router := api.New(t)
	rssID := rssSource(t, router)
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "Fetched", "link": "https://example.test/fetched", "description": "From feed",
	}, 201))
	require.Nil(t, created.Body)

	// Act
	updated := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "PUT", "/api/v1/entries/"+created.ID+"/body", map[string]any{
		"body": "# Added later",
	}, 200))

	// Assert
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, rssID, updated.SourceID)
	require.Equal(t, "Fetched", updated.Title)
	require.Equal(t, "https://example.test/fetched", updated.Link)
	require.NotNil(t, updated.Body)
	require.Equal(t, "# Added later", *updated.Body)
}

func TestReplacingMissingEntryBodyIsRejected(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/entries/00000000-0000-4000-8000-000000000099/body", map[string]any{
		"body": "# Missing",
	}, 404))

	// Assert
	require.Equal(t, "NOT_FOUND", failure.Code)
}

func TestReplacingEntryBodyRejectsInvalidEntryID(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/entries/not-a-uuid/body", map[string]any{
		"body": "# Bad",
	}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
}
