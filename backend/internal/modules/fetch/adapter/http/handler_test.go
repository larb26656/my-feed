package http_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/uuid"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

type rssSource struct{ ID string }

type fetchJob struct {
	ID, SourceID, Status string
	Attempt              int
	MaxAttempts          int
	EntriesCreated       int
}

func createRSSSource(t *testing.T, router http.Handler, name, feedURL string) rssSource {
	t.Helper()
	return decodeSuccess[rssSource](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": name, "type": "rss", "config": map[string]any{"url": feedURL},
	}, 201))
}

func createPushSource(t *testing.T, router http.Handler, name string) rssSource {
	t.Helper()
	return decodeSuccess[rssSource](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": name, "type": "push", "config": map[string]any{},
	}, 201))
}

func createYouTubeSource(t *testing.T, router http.Handler, name, channelID string) rssSource {
	t.Helper()
	return decodeSuccess[rssSource](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": name, "type": "youtube", "config": map[string]any{"channelId": channelID},
	}, 201))
}

func finishPendingJobForSource(t *testing.T, pool *database.Pool, sourceID string) {
	t.Helper()
	repo := fetchsqlite.NewRepository(pool)
	id, err := uuid.Parse(sourceID)
	require.NoError(t, err)
	job, err := repo.GetUnfinishedFetchJobBySourceID(context.Background(), id)
	require.NoError(t, err)
	require.NoError(t, job.FailPending())
	require.NoError(t, repo.UpdateFetchJob(context.Background(), job))
}

func TestCreatingManualFetchJobReturnsPendingJob(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	router := api.NewWithPool(t, t.TempDir(), pool)
	subscription := createYouTubeSource(t, router, "Channel", "UC1234567890123456789012")
	finishPendingJobForSource(t, pool, subscription.ID)

	// Act
	created := decodeSuccess[fetchJob](t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]string{"sourceId": subscription.ID}, 201))

	// Assert
	require.NotEmpty(t, created.ID)
	require.Equal(t, subscription.ID, created.SourceID)
	require.Equal(t, "pending", created.Status)
	require.Equal(t, 0, created.Attempt)
	got := decodeSuccess[fetchJob](t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+created.ID, nil, 200))
	require.Equal(t, created, got)
}

func TestCreatingManualFetchJobRejectsMissingSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	missing := uuid.NewString()

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]string{"sourceId": missing}, 404))

	// Assert
	require.Equal(t, "NOT_FOUND", failure.Code)
}

func TestCreatingManualFetchJobRejectsDeactivatedSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	subscription := createRSSSource(t, router, "News", "https://example.test/rss")
	testkit.Request(t, router, "POST", "/api/v1/sources/"+subscription.ID+"/deactivate", nil, 200)

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]string{"sourceId": subscription.ID}, 409))

	// Assert
	require.Equal(t, "CONFLICT", failure.Code)
}

func TestCreatingManualFetchJobRejectsNonFetchableSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	push := createPushSource(t, router, "Alerts")

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]string{"sourceId": push.ID}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
}

func TestCreatingManualFetchJobConflictsWhenUnfinishedJobExists(t *testing.T) {
	// Arrange
	router := api.New(t)
	subscription := createYouTubeSource(t, router, "Channel", "UC1234567890123456789012")

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]string{"sourceId": subscription.ID}, 409))

	// Assert
	require.Equal(t, "CONFLICT", failure.Code)
}

func TestCreatingManualFetchJobRejectsMissingSourceID(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/fetch-jobs/", map[string]any{}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
}

func TestGetFetchJobReturnsStoredJob(t *testing.T) {
	// Arrange
	router := api.New(t)
	subscription := createYouTubeSource(t, router, "Channel", "UC1234567890123456789012")
	jobs := decodeSuccess[[]fetchJob](t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/?sourceId="+subscription.ID, nil, 200))
	require.Len(t, jobs, 1)

	// Act
	got := decodeSuccess[fetchJob](t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+jobs[0].ID, nil, 200))

	// Assert
	require.Equal(t, jobs[0], got)
	require.Equal(t, "pending", got.Status)
}

func TestGetFetchJobRejectsInvalidAndMissingIDs(t *testing.T) {
	for _, scenario := range []struct {
		name, id, code string
		status         int
	}{
		{"invalid ID", "not-a-uuid", "VALIDATION", 400},
		{"missing job", uuid.NewString(), "NOT_FOUND", 404},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			// Arrange
			router := api.New(t)

			// Act
			failure := decodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+scenario.id, nil, scenario.status))

			// Assert
			require.Equal(t, scenario.code, failure.Code)
		})
	}
}

func TestListFetchJobsReturnsCursorPage(t *testing.T) {
	// Arrange
	router := api.New(t)
	first := createYouTubeSource(t, router, "Alpha", "UC1234567890123456789012")
	second := createYouTubeSource(t, router, "Beta", "UCabcdefghijklmnopqrstuv")

	// Act
	page := decodeFetchJobPage(t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/?pageSize=1", nil, 200))

	// Assert
	require.Len(t, page.Data, 1)
	require.Equal(t, 1, page.Meta.PageSize)
	require.NotEmpty(t, page.Meta.NextCursor)
	seen := map[string]bool{page.Data[0].ID: true}

	next := decodeFetchJobPage(t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/?pageSize=1&cursor="+url.QueryEscape(page.Meta.NextCursor), nil, 200))
	require.Len(t, next.Data, 1)
	require.False(t, seen[next.Data[0].ID])
	seen[next.Data[0].ID] = true

	bySource := decodeSuccess[[]fetchJob](t, testkit.Request(t, router, "GET", fmt.Sprintf("/api/v1/fetch-jobs/?sourceId=%s&status=pending", first.ID), nil, 200))
	require.Len(t, bySource, 1)
	require.Equal(t, first.ID, bySource[0].SourceID)

	filteredSecond := decodeSuccess[[]fetchJob](t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/?sourceId="+second.ID, nil, 200))
	require.Len(t, filteredSecond, 1)
	require.Equal(t, second.ID, filteredSecond[0].SourceID)
}

func TestListFetchJobsRejectsInvalidPageSize(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	failure := decodeFailure(t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/?pageSize=many", nil, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
}

type fetchJobPage struct {
	Success bool
	Data    []fetchJob
	Meta    httpx.CursorMeta
}

func decodeFetchJobPage(t *testing.T, response *httptest.ResponseRecorder) fetchJobPage {
	t.Helper()
	body := testkit.Decode[fetchJobPage](t, response)
	require.True(t, body.Success)
	require.Positive(t, body.Meta.PageSize)
	return body
}

func decodeSuccess[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	return testkit.DecodeSuccess[T](t, response)
}

func decodeFailure(t *testing.T, response *httptest.ResponseRecorder) httpx.ErrorBody {
	t.Helper()
	return testkit.DecodeFailure(t, response)
}
