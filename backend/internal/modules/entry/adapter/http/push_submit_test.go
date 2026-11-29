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
	return testkit.DecodeSuccess[struct{ ID string }](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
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
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))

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
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Workflow")
	rssID := rssSource(t, router)
	manualID := testkit.DecodeSuccess[[]struct{ ID, Type string }](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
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
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", tc.body, tc.status))
			// Assert
			require.Equal(t, tc.code, failure.Code)
		})
	}

	// Act
	testkit.Request(t, router, "POST", "/api/v1/sources/"+pushID+"/reactivate", nil, 200)
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Resumed", "link": "https://example.test/resumed",
	}, 201))

	// Assert
	require.Equal(t, "created", created.Outcome)
}

func TestDuplicateURLSubmissionReturnsAlreadyExistsWithoutChangingEntry(t *testing.T) {
	// Arrange
	router := api.New(t)
	ownerPush := createPushSource(t, router, "Owner")
	otherPush := createPushSource(t, router, "Other")
	rssID := rssSource(t, router)

	original := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Original", "description": "Keep me", "link": "https://example.test/shared",
	}, 201))
	require.Equal(t, "created", original.Outcome)

	// Act
	sameSource := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Changed", "description": "Should not apply", "link": "https://example.test/shared",
	}, 200))
	// Assert
	require.Equal(t, "already_exists", sameSource.Outcome)
	require.Equal(t, original.Entry.ID, sameSource.Entry.ID)
	require.Equal(t, "Original", sameSource.Entry.Title)
	require.Equal(t, "Keep me", sameSource.Entry.Description)
	require.Equal(t, ownerPush, sameSource.Entry.SourceID)

	// Act
	otherPushDup := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": otherPush, "title": "From other", "link": "https://example.test/shared",
	}, 200))
	// Assert
	require.Equal(t, "already_exists", otherPushDup.Outcome)
	require.Equal(t, original.Entry.ID, otherPushDup.Entry.ID)
	require.Equal(t, ownerPush, otherPushDup.Entry.SourceID)

	// Act
	fetched := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]string{
		"sourceId": rssID, "title": "Fetched", "link": "https://example.test/fetched",
	}, 201))
	fromPush := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": ownerPush, "title": "Attempt", "link": "https://example.test/fetched",
	}, 200))
	// Assert
	require.Equal(t, "already_exists", fromPush.Outcome)
	require.Equal(t, fetched.ID, fromPush.Entry.ID)
	require.Equal(t, rssID, fromPush.Entry.SourceID)
	require.Equal(t, "Fetched", fromPush.Entry.Title)

	// Act
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+original.Entry.ID, nil, 200))
	// Assert
	require.Equal(t, "Original", got.Title)
	require.Equal(t, "Keep me", got.Description)
	require.Equal(t, ownerPush, got.SourceID)
}

func TestConcurrentDuplicateURLSubmissionsShareOwningEntry(t *testing.T) {
	// Arrange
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
	// Act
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
			body := testkit.DecodeSuccess[pushSubmitResult](t, rec)
			results[i] = result{status: rec.Code, outcome: body.Outcome, id: body.Entry.ID}
		}(i)
	}
	wg.Wait()

	// Assert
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

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	// Assert
	require.Len(t, page.Data, 1)
	require.Equal(t, owner, page.Data[0].ID)
}

func TestSubmitDuringDeactivateRaceRejectsInactiveDestination(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Lifecycle")
	testkit.Request(t, router, "POST", "/api/v1/sources/"+sourceID+"/deactivate", nil, 200)

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Too late", "link": "https://example.test/too-late",
	}, 409))

	// Assert
	require.Equal(t, "SOURCE_DEACTIVATED", failure.Code)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	// Assert
	require.Empty(t, page.Data)
}

func TestLinklessMarkdownSubmissionsEachCreateSeparateEntries(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Daily")
	payload := map[string]any{
		"sourceId": sourceID, "title": "Report", "description": "Same shape", "body": "## Same markdown",
	}

	// Act
	first := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))
	second := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))

	// Assert
	require.Equal(t, "created", first.Outcome)
	require.Equal(t, "created", second.Outcome)
	require.NotEqual(t, first.Entry.ID, second.Entry.ID)

	// Act
	page := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	// Assert
	require.Len(t, page.Data, 2)
	require.ElementsMatch(t, []string{first.Entry.ID, second.Entry.ID}, idsOf(page.Data))
}

func TestPushSubmitRequiresBodyOrURL(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Needs content")

	// Act
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Empty", "description": "No content",
	}, 400))

	// Assert
	require.Equal(t, "VALIDATION", failure.Code)
	require.Contains(t, failure.Message, "body or link")

	// Act
	blankBody := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Blank", "body": "   ", "link": "",
	}, 400))

	// Assert
	require.Equal(t, "VALIDATION", blankBody.Code)
}

func TestURLDuplicateKeepsAlreadyExistsWhenBodyIsAlsoSubmitted(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Owner")
	original := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Original", "description": "Keep", "link": "https://example.test/dup-body", "body": "# Keep body",
	}, 201))

	// Act
	dup := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "Changed", "description": "Nope", "link": "https://example.test/dup-body", "body": "# Changed body",
	}, 200))

	// Assert
	require.Equal(t, "already_exists", dup.Outcome)
	require.Equal(t, original.Entry.ID, dup.Entry.ID)
	require.Equal(t, "Original", dup.Entry.Title)
	require.Equal(t, "Keep", dup.Entry.Description)
	require.NotNil(t, dup.Entry.Body)
	require.Equal(t, "# Keep body", *dup.Entry.Body)
}

func TestURLOnlyPushSubmissionLeavesBodyAbsent(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Links")

	// Act
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": sourceID, "title": "URL only", "link": "https://example.test/url-only",
	}, 201))

	// Assert
	require.Nil(t, created.Entry.Body)

	// Act
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+created.Entry.ID, nil, 200))
	// Assert
	require.Nil(t, got.Body)
	require.Equal(t, "https://example.test/url-only", got.Link)
}

func TestHistoricalEntriesRemainReadableWithoutBody(t *testing.T) {
	// Arrange
	router := api.New(t)
	rssID := rssSource(t, router)

	// Act
	created := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "Fetched", "link": "https://example.test/historical", "description": "From feed",
	}, 201))

	// Assert
	require.Nil(t, created.Body)

	// Act
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+created.ID, nil, 200))
	// Assert
	require.Nil(t, got.Body)
	require.Equal(t, "Fetched", got.Title)
}

func TestSubmittingMarkdownBodyToPushSourceIsReadableWithoutURL(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Reports")
	markdown := "# Briefing\n\nSee [docs](https://example.test/docs)."

	// Act
	created := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId":    sourceID,
		"title":       "Standalone report",
		"description": "Short blurb",
		"body":        markdown,
	}, 201))

	// Assert
	require.Equal(t, "created", created.Outcome)
	require.Empty(t, created.Entry.Link)
	require.NotNil(t, created.Entry.Body)
	require.Equal(t, markdown, *created.Entry.Body)

	// Act
	got := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "GET", "/api/v1/entries/"+created.Entry.ID, nil, 200))
	// Assert
	require.NotNil(t, got.Body)
	require.Equal(t, markdown, *got.Body)
	require.Equal(t, "Short blurb", got.Description)
	require.Empty(t, got.Link)

	// Act
	onSource := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/entries/?sourceId="+sourceID, nil, 200))
	// Assert
	require.Len(t, onSource.Data, 1)
	require.NotNil(t, onSource.Data[0].Body)
	require.Equal(t, markdown, *onSource.Data[0].Body)

	// Act
	feed := decodePage(t, testkit.Request(t, router, "GET", "/api/v1/feed?mode=newest", nil, 200))
	// Assert
	require.Contains(t, idsOf(feed.Data), created.Entry.ID)
	for _, e := range feed.Data {
		if e.ID == created.Entry.ID {
			require.NotNil(t, e.Body)
			require.Equal(t, markdown, *e.Body)
		}
	}
}

func TestPushSubmitLeavesSaveLinkAndIngestRefreshBehaviorIntact(t *testing.T) {
	// Arrange
	router := api.New(t)
	pushID := createPushSource(t, router, "Push")
	rssID := rssSource(t, router)

	// Act
	testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", map[string]any{
		"sourceId": pushID, "title": "Pushed", "link": "https://example.test/pushed-only",
	}, 201))

	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{
		"title": "Bookmark", "link": "https://example.test/bookmark",
	}, 201))
	refreshedSave := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", map[string]any{
		"title": "Updated bookmark", "link": "https://example.test/bookmark",
	}, 200))
	// Assert
	require.Equal(t, saved.ID, refreshedSave.ID)
	require.Equal(t, "Updated bookmark", refreshedSave.Title)

	// Act
	ingested := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "News", "link": "https://example.test/news",
	}, 201))
	refreshedIngest := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/", map[string]any{
		"sourceId": rssID, "title": "Updated news", "link": "https://example.test/news",
	}, 200))

	// Assert
	require.Equal(t, ingested.ID, refreshedIngest.ID)
	require.Equal(t, "Updated news", refreshedIngest.Title)
}

func TestManualAndPushEntriesStoreBodyImageAndPublishedTime(t *testing.T) {
	// Arrange
	router := api.New(t)
	sourceID := createPushSource(t, router, "Briefings")
	payload := map[string]any{"title": "Notes", "body": "# Details", "thumbnail": "https://example.test/image.png", "publishedAt": "2025-01-02T03:04:05Z"}

	// Act
	manual := testkit.DecodeSuccess[entry](t, testkit.Request(t, router, "POST", "/api/v1/entries/save-link", payload, 201))
	payload["sourceId"] = sourceID
	pushed := testkit.DecodeSuccess[pushSubmitResult](t, testkit.Request(t, router, "POST", "/api/v1/entries/push", payload, 201))

	// Assert
	for _, got := range []entry{manual, pushed.Entry} {
		require.NotNil(t, got.Body)
		require.Equal(t, "# Details", *got.Body)
		require.NotNil(t, got.Thumbnail)
		require.Equal(t, "https://example.test/image.png", *got.Thumbnail)
		require.NotNil(t, got.PublishedAt)
		require.Equal(t, "2025-01-02T03:04:05Z", *got.PublishedAt)
	}
}
