//go:build integration
// +build integration

package http_test

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

type pins struct {
	Sources  []source `json:"sources"`
	Revision int64    `json:"revision"`
}

func TestPinnedSourcesStartEmpty(t *testing.T) {
	// Arrange
	router := api.New(t)
	// Act
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
	// Assert
	require.NotNil(t, got.Sources)
	require.Empty(t, got.Sources)
	require.Zero(t, got.Revision)
}

func TestPinningSavedLinksAppendsAndPersists(t *testing.T) {
	// Arrange
	router := api.New(t)
	sources := testkit.DecodeSuccess[[]source](t, testkit.Request(t, router, "GET", "/api/v1/sources", nil, 200))
	// Act
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "PUT", "/api/v1/sources/"+sources[0].ID+"/pin", nil, 200))
	stored := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
	// Assert
	require.Equal(t, []source{sources[0]}, got.Sources)
	require.EqualValues(t, 1, got.Revision)
	require.Equal(t, got, stored)
}

func TestUnpinningASourceReturnsTheRemainingCollection(t *testing.T) {
	// Arrange
	router := api.New(t)
	src := createRSSSource(t, router, "News", "https://example.test/pins")
	pinned := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200))
	// Act
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "DELETE", "/api/v1/sources/"+src.ID+"/pin", nil, 200))
	// Assert
	require.Empty(t, got.Sources)
	require.Equal(t, pinned.Revision+1, got.Revision)
}

func TestSavingAPinDraftReordersAndRemovesPins(t *testing.T) {
	// Arrange
	router := api.New(t)
	first := createRSSSource(t, router, "First", "https://example.test/first-pin")
	second := createRSSSource(t, router, "Second", "https://example.test/second-pin")
	third := createRSSSource(t, router, "Third", "https://example.test/third-pin")
	for _, src := range []source{first, second, third} {
		testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200)
	}
	// Act
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "PUT", "/api/v1/sources/pins", map[string]any{"sourceIds": []string{third.ID, first.ID}, "revision": 3}, 200))
	// Assert
	require.Equal(t, []source{third, first}, got.Sources)
	require.EqualValues(t, 4, got.Revision)
}

func TestSourceLifecycleInvalidatesPinDrafts(t *testing.T) {
	for _, action := range []string{"deactivate", "delete"} {
		t.Run(action, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			src := createRSSSource(t, router, "News", "https://example.test/lifecycle-pin")
			testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200)
			// Act
			if action == "delete" {
				testkit.Request(t, router, "DELETE", "/api/v1/sources/"+src.ID, nil, 204)
			} else {
				testkit.Request(t, router, "POST", "/api/v1/sources/"+src.ID+"/deactivate", nil, 200)
			}
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/sources/pins", map[string]any{"sourceIds": []string{src.ID}, "revision": 1}, 409))
			current := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
			// Assert
			require.Equal(t, "SOURCE_PINS_STALE", failure.Code)
			require.Empty(t, current.Sources)
			require.EqualValues(t, 2, current.Revision)
		})
	}
}

func TestConcurrentPinsCannotExceedTheSharedLimit(t *testing.T) {
	// Arrange
	router := api.New(t)
	ids := make([]string, 11)
	for i := range ids {
		ids[i] = createRSSSource(t, router, fmt.Sprintf("Source %d", i), fmt.Sprintf("https://example.test/concurrent-%d", i)).ID
	}
	start := make(chan struct{})
	statuses := make(chan int, len(ids))
	// Act
	for _, id := range ids {
		go func(id string) {
			<-start
			request := httptest.NewRequest("PUT", "/api/v1/sources/"+id+"/pin", nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			statuses <- response.Code
		}(id)
	}
	close(start)
	successes, conflicts := 0, 0
	for range ids {
		switch <-statuses {
		case 200:
			successes++
		case 409:
			conflicts++
		}
	}
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
	// Assert
	require.Equal(t, 10, successes)
	require.Equal(t, 1, conflicts)
	require.Len(t, got.Sources, 10)
	require.EqualValues(t, 10, got.Revision)
	pinned := map[string]bool{}
	for _, src := range got.Sources {
		pinned[src.ID] = true
	}
	for _, id := range ids {
		if !pinned[id] {
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/sources/"+id+"/pin", nil, 409))
			require.Equal(t, "SOURCE_PIN_LIMIT", failure.Code)
			require.Contains(t, failure.Message, "Unpin another Source")
		}
	}
}

func TestPinDraftRequiresRevisionAndRejectsInvalidMembership(t *testing.T) {
	for _, scenario := range []struct {
		name string
		body func(string) map[string]any
	}{
		{"missing revision", func(id string) map[string]any { return map[string]any{"sourceIds": []string{id}} }},
		{"negative revision", func(id string) map[string]any { return map[string]any{"sourceIds": []string{}, "revision": -1} }},
		{"missing source IDs", func(id string) map[string]any { return map[string]any{"revision": 0} }},
		{"duplicate IDs", func(id string) map[string]any { return map[string]any{"sourceIds": []string{id, id}, "revision": 1} }},
		{"new pin", func(id string) map[string]any { return map[string]any{"sourceIds": []string{id}, "revision": 0} }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			src := createRSSSource(t, router, "News", "https://example.test/validation-pin")
			if scenario.name == "duplicate IDs" {
				testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200)
			}
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/sources/pins", scenario.body(src.ID), 400))
			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		})
	}
}

func TestImmediatePinCommandsAreIdempotent(t *testing.T) {
	for _, action := range []string{"pin", "unpin"} {
		t.Run(action, func(t *testing.T) {
			// Arrange
			router := api.New(t)
			src := createRSSSource(t, router, "News", "https://example.test/idempotent-pin")
			method := "PUT"
			if action == "unpin" {
				method = "DELETE"
			}
			first := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, method, "/api/v1/sources/"+src.ID+"/pin", nil, 200))
			// Act
			second := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, method, "/api/v1/sources/"+src.ID+"/pin", nil, 200))
			// Assert
			require.Equal(t, first, second)
		})
	}
}

func TestReactivatingASourceDoesNotRestoreItsPin(t *testing.T) {
	// Arrange
	router := api.New(t)
	src := createRSSSource(t, router, "News", "https://example.test/reactivate-pin")
	testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200)
	testkit.Request(t, router, "POST", "/api/v1/sources/"+src.ID+"/deactivate", nil, 200)
	// Act
	testkit.Request(t, router, "POST", "/api/v1/sources/"+src.ID+"/reactivate", nil, 200)
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
	// Assert
	require.Empty(t, got.Sources)
	require.EqualValues(t, 2, got.Revision)
}

func TestStaleDraftDoesNotOverwriteAConcurrentPin(t *testing.T) {
	// Arrange
	router := api.New(t)
	src := createRSSSource(t, router, "News", "https://example.test/stale-pin")
	pinned := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "PUT", "/api/v1/sources/"+src.ID+"/pin", nil, 200))
	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "PUT", "/api/v1/sources/pins", map[string]any{"sourceIds": []string{}, "revision": 0}, 409))
	got := testkit.DecodeSuccess[pins](t, testkit.Request(t, router, "GET", "/api/v1/sources/pins", nil, 200))
	// Assert
	require.Equal(t, "SOURCE_PINS_STALE", failure.Code)
	require.Equal(t, pinned, got)
}
