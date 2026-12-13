package http_test

import (
	"testing"

	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestDeletedEntryCanBeImportedAgain(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "News")
	payload := map[string]any{"sourceId": sourceID, "title": "Article", "link": "https://example.test/article", "body": "Original"}
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/"+created.Entry.ID+"/save", nil, 200)

	// Act
	testkit.Request(t, router, "DELETE", "/api/v1/entries/"+created.Entry.ID, nil, 204)

	// Assert
	testkit.Request(t, router, "GET", "/api/v1/entries/"+created.Entry.ID, nil, 404)
	require.NotContains(t, idsOf(decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=newest", nil, 200)).Data), created.Entry.ID)
	again := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))
	require.Equal(t, "created", again.Outcome)
	require.NotEqual(t, created.Entry.ID, again.Entry.ID)
}

func TestDeleteMissingEntryReturnsNotFound(t *testing.T) {
	// Arrange
	router := api.New(t)
	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "DELETE", "/api/v1/entries/00000000-0000-4000-8000-000000000099", nil, 404))
	// Assert
	require.Equal(t, "NOT_FOUND", failure.Code)
}
