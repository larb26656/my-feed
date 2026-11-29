package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestDeleteActivePushSourceRemovesEntriesIncludingSaved(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Briefings")
	otherID := createPushSource(t, router, "Other push")

	pushed := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Briefing", "link": "https://example.test/briefing",
	}, 201))
	savedPushed := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/"+pushed.Entry.ID+"/save", nil, 200))
	require.NotNil(t, savedPushed.SavedAt)

	other := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": otherID, "title": "Keep", "link": "https://example.test/keep",
	}, 201))
	savedOther := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/"+other.Entry.ID+"/save", nil, 200))
	require.NotNil(t, savedOther.SavedAt)

	manualEntry := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{
		"title": "Manual bookmark", "link": "https://example.test/manual-bookmark",
	}, 201))

	count := testkit.DecodeSuccess[struct {
		Count int `json:"count"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/entries/saved-count", nil, 200))
	require.Equal(t, 2, count.Count)

	preview := testkit.DecodeSuccess[struct {
		EntryCount int `json:"entryCount"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/"+pushID+"/deletion-preview", nil, 200))
	require.Equal(t, 1, preview.EntryCount)

	// Act
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+pushID, nil, 204)

	// Assert
	testkit.Request(t, router, "GET", "/api/v1/sources/"+pushID, nil, 404)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+pushed.Entry.ID, nil, 404)

	count = testkit.DecodeSuccess[struct {
		Count int `json:"count"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/entries/saved-count", nil, 200))
	require.Equal(t, 1, count.Count)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+other.Entry.ID, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+manualEntry.ID, nil, 200)

	testkit.Request(t, router, "GET", "/api/v1/sources/"+otherID, nil, 200)
	manual := testkit.DecodeSuccess[[]struct {
		ID string `json:"id"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/?typeEqual=manual", nil, 200))
	require.Len(t, manual, 1)
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+manual[0].ID, nil, 409)
}

func TestDeleteDeactivatedPushSourceRemovesEntries(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Paused")
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Note", "link": "https://example.test/paused-note",
	}, 201))
	testkit.Request(t, router, "POST", "/api/v1/sources/"+pushID+"/deactivate", nil, 200)

	// Act
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+pushID, nil, 204)

	// Assert
	testkit.Request(t, router, "GET", "/api/v1/sources/"+pushID, nil, 404)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+created.Entry.ID, nil, 404)
}

func TestSubmitRejectedAfterPushSourceDeleted(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Gone")
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+pushID, nil, 204)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Too late", "link": "https://example.test/too-late-delete",
	}, 404))

	// Assert
	require.Equal(t, "NOT_FOUND", failure.Code)
}

func TestDeletionPreviewCountsAllPushEntries(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Many")
	const n = 105
	for i := range n {
		testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
			"sourceId": pushID,
			"title":    fmt.Sprintf("Note %d", i),
			"body":     fmt.Sprintf("# Body %d", i),
		}, 201))
	}

	// Act
	preview := testkit.DecodeSuccess[struct {
		EntryCount int `json:"entryCount"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/"+pushID+"/deletion-preview", nil, 200))

	// Assert
	require.Equal(t, n, preview.EntryCount)
}

func TestConcurrentDeleteAndSubmitOnPushSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Race")

	var wg sync.WaitGroup
	results := make(chan int, 32)
	for range 16 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			raw, err := json.Marshal(map[string]any{
				"sourceId": pushID,
				"title":    "Race",
				"link":     "https://example.test/race-" + uuid.NewString(),
			})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/entries/push", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			results <- rec.Code
		}()
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/sources/"+pushID, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			results <- rec.Code
		}()
	}

	// Act
	wg.Wait()
	close(results)

	// Assert
	var deletes, created, rejected int
	for code := range results {
		switch code {
		case http.StatusNoContent:
			deletes++
		case http.StatusCreated:
			created++
		case http.StatusNotFound, http.StatusConflict:
			rejected++
		default:
			t.Fatalf("unexpected status %d", code)
		}
	}
	require.GreaterOrEqual(t, deletes, 1)
	testkit.Request(t, router, "GET", "/api/v1/sources/"+pushID, nil, 404)
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "After", "link": "https://example.test/after-race",
	}, 404))
	require.Equal(t, "NOT_FOUND", failure.Code)
	require.GreaterOrEqual(t, created+rejected, 1)
}
