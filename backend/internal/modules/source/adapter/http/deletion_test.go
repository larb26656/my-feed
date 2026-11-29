package http_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func TestDeletionPreviewOfEmptySource(t *testing.T) {
	// Act
	router := api.New(t)
	src := createRSSSource(t, router, "News", "https://example.test/news")
	got := testkit.DecodeSuccess[struct {
		EntryCount int `json:"entryCount"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/sources/"+src.ID+"/deletion-preview", nil, 200))
	require.Equal(t, 0, got.EntryCount)
}

func TestDeletionPreviewCountsOnlySourceEntriesAccurately(t *testing.T) {
	// Arrange
	router := api.New(t)
	src := createRSSSource(t, router, "News", "https://example.test/news")
	other := createRSSSource(t, router, "Other", "https://example.test/other")
	path := "/api/v1/sources/" + src.ID + "/deletion-preview"
	testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": other.ID, "title": "Other", "link": "https://example.test/other"}, 201)
	var first string
	for i := 0; i < 101; i++ {
		entry := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": src.ID, "title": "Entry", "link": fmt.Sprintf("https://example.test/%d", i)}, 201))
		if i == 0 {
			first = entry.ID
			testkit.Request(t, router, "POST", "/api/v1/entries/"+first+"/save", nil, 200)
		}
		if i == 98 || i == 99 || i == 100 {
			got := testkit.DecodeSuccess[struct {
				EntryCount int `json:"entryCount"`
			}](t, testkit.Request(t, router, "GET", path, nil, 200))
			require.Equal(t, i+1, got.EntryCount)
		}
	}
	testkit.Request(t, router, "GET", "/api/v1/entries/"+first, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/sources/"+uuid.NewString()+"/deletion-preview", nil, 404)
	all := testkit.DecodeSuccess[[]source](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	testkit.Request(t, router, "GET", "/api/v1/sources/"+all[0].ID+"/deletion-preview", nil, 409)
}

func TestDeleteSourceRemovesEntriesAndPreservesOthers(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	router := api.NewWithPool(t, t.TempDir(), pool)
	src := createRSSSource(t, router, "News", "https://example.test/news")
	other := createRSSSource(t, router, "Other", "https://example.test/other")
	otherEntry := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": other.ID, "title": "Other", "link": "https://example.test/other-entry"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/"+otherEntry.ID+"/save", nil, 200)
	job, otherJob := uuid.NewString(), uuid.NewString()
	_, err := pool.Exec(`INSERT INTO fetch_jobs (id, source_id, status, attempt, next_attempt_at) VALUES (?, ?, 'pending', 1, '2099-01-01T00:00:00Z'), (?, ?, 'succeeded', 1, NULL)`, job, src.ID, otherJob, other.ID)
	require.NoError(t, err)
	entry := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": src.ID, "title": "Entry", "link": "https://example.test/entry"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/entries/"+entry.ID+"/save", nil, 200)
	before := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/entries/?savedOnly=true", nil, 200))
	require.Len(t, before, 2)
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+src.ID, nil, 204)
	after := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/entries/?savedOnly=true", nil, 200))
	require.Len(t, after, 1)
	require.Equal(t, otherEntry.ID, after[0].ID)
	count := testkit.DecodeSuccess[struct{ Count int }](t, testkit.Request(t, router, "GET", "/api/v1/entries/saved-count", nil, 200))
	require.Equal(t, 1, count.Count)
	testkit.Request(t, router, "GET", "/api/v1/sources/"+src.ID, nil, 404)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+entry.ID, nil, 404)
	testkit.Request(t, router, "GET", "/api/v1/sources/"+other.ID, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+otherEntry.ID, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+job, nil, 404)
	testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+otherJob, nil, 200)
}

func TestDeleteSourceRunningJobConflictAndRetry(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	router := api.NewWithPool(t, t.TempDir(), pool)
	src := createRSSSource(t, router, "News", "https://example.test/news")
	entry := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": src.ID, "title": "Entry", "link": "https://example.test/one"}, 201))
	job := uuid.NewString()
	_, err := pool.Exec(`INSERT INTO fetch_jobs (id, source_id, status) VALUES (?, ?, 'running')`, job, src.ID)
	require.NoError(t, err)
	path := "/api/v1/sources/" + src.ID
	testkit.Request(t, router, "DELETE", path, nil, 409)
	testkit.Request(t, router, "GET", path, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+entry.ID, nil, 200)
	testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+job, nil, 200)
	_, err = pool.Exec(`UPDATE fetch_jobs SET status='succeeded' WHERE id=?`, job)
	require.NoError(t, err)
	testkit.Request(t, router, "DELETE", path, nil, 204)
	testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+job, nil, 404)
}

func TestDeleteSourceGuardsAndDeactivatedSource(t *testing.T) {
	// Act
	router := api.New(t)
	all := testkit.DecodeSuccess[[]source](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+all[0].ID, nil, 409)
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+uuid.NewString(), nil, 404)
	src := createRSSSource(t, router, "News", "https://example.test/news")
	testkit.Request(t, router, "GET", "/api/v1/sources/"+src.ID+"/deletion-preview", nil, 200)
	entry := testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{"sourceId": src.ID, "title": "Added later", "link": "https://example.test/later"}, 201))
	testkit.Request(t, router, "POST", "/api/v1/sources/"+src.ID+"/deactivate", nil, 200)
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+src.ID, nil, 204)
	testkit.Request(t, router, "GET", "/api/v1/entries/"+entry.ID, nil, 404)
	createRSSSource(t, router, "News again", "https://example.test/news")
}

func TestDeleteYouTubeSourceRemovesPendingFetchJob(t *testing.T) {
	// Act
	router := api.New(t)
	src := testkit.DecodeSuccess[source](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{"name": "Channel", "type": "youtube", "config": map[string]any{"channelId": "UC1234567890123456789012"}}, 201))
	jobs := testkit.DecodeSuccess[[]struct{ ID string }](t, testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/", nil, 200))
	require.Len(t, jobs, 1)
	testkit.Request(t, router, "DELETE", "/api/v1/sources/"+src.ID, nil, 204)
	testkit.Request(t, router, "GET", "/api/v1/fetch-jobs/"+jobs[0].ID, nil, 404)
}
