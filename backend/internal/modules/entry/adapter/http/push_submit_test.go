package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

type pushSubmitResult struct {
	Outcome string `json:"outcome"`
	Entry   entry  `json:"entry"`
}

func createPushSource(t *testing.T, router http.Handler, name string) string {
	t.Helper()
	return decodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": name, "type": "push", "config": map[string]any{},
	}, 201)).ID
}

func TestSubmittingURLToActivePushSourceCreatesEntry(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Daily briefing")
	payload := map[string]any{
		"sourceId":    sourceID,
		"title":       "Briefing",
		"description": "Today's summary",
		"link":        "https://example.test/briefing",
	}

	// Act
	created := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))

	// Assert
	require.Equal(t, "created", created.Outcome)
	require.NotEmpty(t, created.Entry.ID)
	require.Equal(t, sourceID, created.Entry.SourceID)
	require.Equal(t, "Briefing", created.Entry.Title)
	require.Equal(t, "https://example.test/briefing", created.Entry.Link)
	require.Equal(t, "Today's summary", created.Entry.Description)

	onSource := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	require.Len(t, onSource.Data, 1)
	require.Equal(t, created.Entry.ID, onSource.Data[0].ID)

	feed := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=newest", nil, 200))
	require.Contains(t, idsOf(feed.Data), created.Entry.ID)
}

func TestSubmitRejectsMissingInactiveAndNonPushDestinations(t *testing.T) {
	router := api.New(t)
	pushID := createPushSource(t, router, "Workflow")
	rssID := rssSource(t, router)
	manualID := decodeSuccess[[]struct{ ID, Type string }](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	var savedLinks string
	for _, s := range manualID {
		if s.Type == "manual" {
			savedLinks = s.ID
			break
		}
	}
	require.NotEmpty(t, savedLinks)
	testkit.Request(t, router, "POST", "/api/v1/sources/"+pushID+"/deactivate", nil, 200)

	cases := []struct {
		name   string
		body   map[string]any
		status int
		code   string
	}{
		{
			name:   "missing",
			body:   map[string]any{"sourceId": "00000000-0000-4000-8000-000000000099", "title": "X", "link": "https://example.test/missing"},
			status: 404,
			code:   "NOT_FOUND",
		},
		{
			name:   "inactive push",
			body:   map[string]any{"sourceId": pushID, "title": "X", "link": "https://example.test/inactive"},
			status: 409,
			code:   "SOURCE_DEACTIVATED",
		},
		{
			name:   "rss",
			body:   map[string]any{"sourceId": rssID, "title": "X", "link": "https://example.test/rss-dest"},
			status: 400,
			code:   "VALIDATION",
		},
		{
			name:   "manual",
			body:   map[string]any{"sourceId": savedLinks, "title": "X", "link": "https://example.test/manual-dest"},
			status: 400,
			code:   "VALIDATION",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", tc.body, tc.status))
			require.Equal(t, tc.code, failure.Code)
		})
	}

	// Reactivated destination accepts submissions again.
	testkit.Request(t, router, "POST", "/api/v1/sources/"+pushID+"/reactivate", nil, 200)
	created := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Resumed", "link": "https://example.test/resumed",
	}, 201))
	require.Equal(t, "created", created.Outcome)
}

func TestDuplicateURLSubmissionReturnsAlreadyExistsWithoutChangingEntry(t *testing.T) {
	router := api.New(t)
	ownerPush := createPushSource(t, router, "Owner")
	otherPush := createPushSource(t, router, "Other")
	rssID := rssSource(t, router)

	original := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Original", "description": "Keep me", "link": "https://example.test/shared",
	}, 201))
	require.Equal(t, "created", original.Outcome)

	// Same Push Source: no metadata refresh.
	sameSource := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Changed", "description": "Should not apply", "link": "https://example.test/shared",
	}, 200))
	require.Equal(t, "already_exists", sameSource.Outcome)
	require.Equal(t, original.Entry.ID, sameSource.Entry.ID)
	require.Equal(t, "Original", sameSource.Entry.Title)
	require.Equal(t, "Keep me", sameSource.Entry.Description)
	require.Equal(t, ownerPush, sameSource.Entry.SourceID)

	// Another Push Source: still the owning Entry.
	otherPushDup := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": otherPush, "title": "From other", "link": "https://example.test/shared",
	}, 200))
	require.Equal(t, "already_exists", otherPushDup.Outcome)
	require.Equal(t, original.Entry.ID, otherPushDup.Entry.ID)
	require.Equal(t, ownerPush, otherPushDup.Entry.SourceID)

	// URL owned by a fetched Entry.
	fetched := decodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": rssID, "title": "Fetched", "link": "https://example.test/fetched",
	}, 201))
	fromPush := decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Attempt", "link": "https://example.test/fetched",
	}, 200))
	require.Equal(t, "already_exists", fromPush.Outcome)
	require.Equal(t, fetched.ID, fromPush.Entry.ID)
	require.Equal(t, rssID, fromPush.Entry.SourceID)
	require.Equal(t, "Fetched", fromPush.Entry.Title)

	got := decodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+original.Entry.ID, nil, 200))
	require.Equal(t, "Original", got.Title)
	require.Equal(t, "Keep me", got.Description)
	require.Equal(t, ownerPush, got.SourceID)
}

func TestConcurrentDuplicateURLSubmissionsShareOwningEntry(t *testing.T) {
	router := api.New(t)
	sourceID := createPushSource(t, router, "Race")
	const link = "https://example.test/concurrent"
	const workers = 16

	type result struct {
		status  int
		outcome string
		id      string
	}
	results := make([]result, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			raw, err := json.Marshal(map[string]any{
				"sourceId": sourceID, "title": "Concurrent", "link": link,
			})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/entries/push", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			body := decodeSuccess[pushSubmitResult](t, rec)
			results[i] = result{status: rec.Code, outcome: body.Outcome, id: body.Entry.ID}
		}(i)
	}
	wg.Wait()

	var owner string
	created := 0
	for _, r := range results {
		require.Contains(t, []int{http.StatusOK, http.StatusCreated}, r.status)
		require.Contains(t, []string{"created", "already_exists"}, r.outcome)
		if owner == "" {
			owner = r.id
		}
		require.Equal(t, owner, r.id)
		if r.outcome == "created" {
			created++
		}
	}
	require.Equal(t, 1, created)

	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	require.Len(t, page.Data, 1)
	require.Equal(t, owner, page.Data[0].ID)
}

func TestSubmitDuringDeactivateRaceRejectsInactiveDestination(t *testing.T) {
	router := api.New(t)
	sourceID := createPushSource(t, router, "Lifecycle")
	testkit.Request(t, router, "POST", "/api/v1/sources/"+sourceID+"/deactivate", nil, 200)

	failure := decodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Too late", "link": "https://example.test/too-late",
	}, 409))
	require.Equal(t, "SOURCE_DEACTIVATED", failure.Code)

	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	require.Empty(t, page.Data)
}

func TestPushSubmitLeavesSaveLinkAndIngestRefreshBehaviorIntact(t *testing.T) {
	router := api.New(t)
	pushID := createPushSource(t, router, "Push")
	rssID := rssSource(t, router)

	decodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Pushed", "link": "https://example.test/pushed-only",
	}, 201))

	saved := decodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{
		"title": "Bookmark", "link": "https://example.test/bookmark",
	}, 201))
	refreshedSave := decodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{
		"title": "Updated bookmark", "link": "https://example.test/bookmark",
	}, 200))
	require.Equal(t, saved.ID, refreshedSave.ID)
	require.Equal(t, "Updated bookmark", refreshedSave.Title)

	ingested := decodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "News", "link": "https://example.test/news",
	}, 201))
	refreshedIngest := decodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "Updated news", "link": "https://example.test/news",
	}, 200))
	require.Equal(t, ingested.ID, refreshedIngest.ID)
	require.Equal(t, "Updated news", refreshedIngest.Title)
}
