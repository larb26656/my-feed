package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/pagemeta"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

func TestBookmarkLinkToolCreatesASavedEntryFromThePage(t *testing.T) {
	// Arrange
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<html><head>
			<meta property="og:title" content="Fetched headline">
			<meta property="og:description" content="Fetched summary">
		</head></html>`)
	}))
	t.Cleanup(srv.Close)
	entries, sources, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(srv.Client()))
	manual, err := sources.GetManual(ctx)
	require.NoError(t, err)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	tool := mcptest.RequireTool(t, session, "bookmark_link")
	rawSchema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	require.ElementsMatch(t, []string{"link"}, schema.Required)
	require.Contains(t, string(schema.Properties["title"]), "overrides the title fetched from the page")
	require.Contains(t, string(schema.Properties["description"]), "overrides the description fetched from the page")
	require.Contains(t, string(schema.Properties["sourceId"]), "Saved links")

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": srv.URL + "/article"},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, "Fetched headline", out.Title)
	require.Equal(t, srv.URL+"/article", out.Link)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Equal(t, manual.ID, stored.SourceID)
	require.Equal(t, "Fetched summary", stored.Description)
	require.NotNil(t, stored.SavedAt)
}

func TestBookmarkLinkToolUsesTheLinkAsTitleWhenTheFetchFails(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("timeout")
	})}))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	link := "https://example.test/down"

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": link},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, link, out.Title)
	require.Equal(t, link, out.Link)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Empty(t, stored.Description)
	require.NotNil(t, stored.SavedAt)
}

func TestBookmarkLinkToolRefreshesADuplicateOnSavedLinks(t *testing.T) {
	// Arrange
	ctx := context.Background()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title := "First headline"
		if n.Add(1) > 1 {
			title = "Second headline"
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><head><meta property="og:title" content="`+title+`"></head></html>`)
	}))
	t.Cleanup(srv.Close)
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(srv.Client()))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	link := srv.URL + "/article"

	// Act
	firstResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": link},
	})
	require.NoError(t, err)
	require.False(t, firstResult.IsError)
	secondResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": link},
	})
	require.NoError(t, err)
	require.False(t, secondResult.IsError)

	// Assert
	first := mcptest.DecodeOutput[bookmarkLinkOut](t, firstResult)
	second := mcptest.DecodeOutput[bookmarkLinkOut](t, secondResult)
	require.True(t, first.Created)
	require.False(t, second.Created)
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, "First headline", first.Title)
	require.Equal(t, "Second headline", second.Title)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(second.ID))
	require.NoError(t, err)
	require.NotNil(t, stored.SavedAt)
}

func TestBookmarkLinkToolMarksAnotherSourcesEntrySavedWithoutMovingIt(t *testing.T) {
	// Arrange
	ctx := context.Background()
	var fetched atomic.Bool
	entries, _, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	rssSrc := sourcefix.New(t, pool).RSS("News", "https://example.test/rss")
	link := "https://example.test/owned"
	ingested, err := entries.IngestEntry(ctx, entrysvc.IngestEntryInput{
		SourceID: rssSrc.ID, Title: "Original", Link: link, Description: "From the feed",
	})
	require.NoError(t, err)
	require.Nil(t, ingested.Entry.SavedAt)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": link},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, result)
	require.False(t, out.Created)
	require.Equal(t, ingested.Entry.ID.String(), out.ID)
	require.Equal(t, "Original", out.Title)
	stored, err := entries.GetEntry(ctx, ingested.Entry.ID)
	require.NoError(t, err)
	require.Equal(t, rssSrc.ID, stored.SourceID)
	require.Equal(t, "Original", stored.Title)
	require.Equal(t, "From the feed", stored.Description)
	require.NotNil(t, stored.SavedAt)
	require.False(t, fetched.Load())
}

func TestBookmarkLinkToolRejectsANonHTTPLink(t *testing.T) {
	// Arrange
	ctx := context.Background()
	var fetched atomic.Bool
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": "ftp://example.com/a"},
	})
	require.NoError(t, err)

	// Assert
	require.Contains(t, mcptest.ErrorText(t, result), "http or https")
	require.False(t, fetched.Load())
}

func TestBookmarkLinkToolUsesCallerTitleAndDescription(t *testing.T) {
	cases := []struct {
		name            string
		args            map[string]any
		wantTitle       string
		wantDescription string
	}{
		{name: "title only", args: map[string]any{"title": " Caller title "}, wantTitle: "Caller title", wantDescription: "Fetched summary"},
		{name: "description only", args: map[string]any{"description": "Caller summary"}, wantTitle: "Fetched headline", wantDescription: "Caller summary"},
		{name: "title and description", args: map[string]any{"title": "Caller title", "description": "Caller summary"}, wantTitle: "Caller title", wantDescription: "Caller summary"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = io.WriteString(w, `<html><head>
					<meta property="og:title" content="Fetched headline">
					<meta property="og:description" content="Fetched summary">
					<meta property="og:image" content="https://cdn.example.test/cover.png">
				</head></html>`)
			}))
			t.Cleanup(srv.Close)
			entries, _, _ := newEntryService(t)
			entries.SetPageMetadata(pagemeta.New(srv.Client()))
			session := mcptest.Connect(t, entrymcp.NewHandler(entries))
			args := map[string]any{"link": srv.URL + "/article"}
			for key, value := range tc.args {
				args[key] = value
			}

			// Act
			created, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "bookmark_link", Arguments: args})
			require.NoError(t, err)
			require.False(t, created.IsError)

			// Assert
			out := mcptest.DecodeOutput[bookmarkLinkOut](t, created)
			require.True(t, out.Created)
			require.Equal(t, tc.wantTitle, out.Title)
			stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
			require.NoError(t, err)
			require.Equal(t, tc.wantDescription, stored.Description)
			require.Equal(t, "https://cdn.example.test/cover.png", *stored.Thumbnail)
			require.NotNil(t, stored.SavedAt)
		})
	}
}

func TestBookmarkLinkToolKeepsCallerTextWhenTheFetchFails(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("timeout")
	})}))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	link := "https://example.test/down"

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": link, "title": "Caller title", "description": "Caller summary"},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, "Caller title", out.Title)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Equal(t, "Caller summary", stored.Description)
	require.Nil(t, stored.Thumbnail)
}

func TestBookmarkLinkToolRejectsATitleOverrideThatIsTooShort(t *testing.T) {
	// Arrange
	ctx := context.Background()
	var fetched atomic.Bool
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bookmark_link",
		Arguments: map[string]any{"link": "https://example.test/a", "title": "ab"},
	})
	require.NoError(t, err)

	// Assert
	require.Contains(t, mcptest.ErrorText(t, result), "between 3 and 255")
	require.False(t, fetched.Load())
}

func TestBookmarkLinkToolRecordsANewEntryOnTheRequestedPushSource(t *testing.T) {
	// Arrange
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><head><meta property="og:title" content="Fetched headline"></head></html>`)
	}))
	t.Cleanup(srv.Close)
	entries, _, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(srv.Client()))
	pushSrc := sourcefix.New(t, pool).Push("Daily briefing")
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "bookmark_link",
		Arguments: map[string]any{
			"link":     srv.URL + "/article",
			"sourceId": pushSrc.ID.String(),
			"title":    "Caller title",
		},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, "Caller title", out.Title)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Equal(t, pushSrc.ID, stored.SourceID)
	require.NotNil(t, stored.SavedAt)
}

func TestBookmarkLinkToolRefreshesAnEntryAlreadyOnTheTargetPushSource(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("timeout")
	})}))
	pushSrc := sourcefix.New(t, pool).Push("Daily briefing")
	link := "https://example.test/briefing"
	first, err := entries.BookmarkLink(ctx, entrysvc.BookmarkLinkInput{SourceID: pushSrc.ID, Link: link, Title: "Original"})
	require.NoError(t, err)
	require.True(t, first.Created)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "bookmark_link",
		Arguments: map[string]any{
			"link":        link,
			"sourceId":    pushSrc.ID.String(),
			"description": "Caller summary",
		},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, result)
	require.False(t, out.Created)
	require.Equal(t, first.Entry.ID.String(), out.ID)
	require.Equal(t, "Original", out.Title)
	stored, err := entries.GetEntry(ctx, first.Entry.ID)
	require.NoError(t, err)
	require.Equal(t, pushSrc.ID, stored.SourceID)
	require.Equal(t, "Caller summary", stored.Description)
	require.NotNil(t, stored.SavedAt)
}

func TestBookmarkLinkToolLeavesAnotherSourceUntouchedWhenAPushSourceIsRequested(t *testing.T) {
	// Arrange
	ctx := context.Background()
	var fetched atomic.Bool
	entries, _, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		fetched.Store(true)
		return nil, errors.New("should not fetch")
	})}))
	fx := sourcefix.New(t, pool)
	pushSrc := fx.Push("Daily briefing")
	rssSrc := fx.RSS("News", "https://example.test/rss")
	link := "https://example.test/owned"
	ingested, err := entries.IngestEntry(ctx, entrysvc.IngestEntryInput{
		SourceID: rssSrc.ID, Title: "Original", Link: link, Description: "From the feed",
	})
	require.NoError(t, err)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "bookmark_link",
		Arguments: map[string]any{
			"link":     link,
			"sourceId": pushSrc.ID.String(),
			"title":    "Caller title",
		},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	// Assert
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, result)
	require.False(t, out.Created)
	require.Equal(t, ingested.Entry.ID.String(), out.ID)
	require.Equal(t, "Original", out.Title)
	stored, err := entries.GetEntry(ctx, ingested.Entry.ID)
	require.NoError(t, err)
	require.Equal(t, rssSrc.ID, stored.SourceID)
	require.Equal(t, "From the feed", stored.Description)
	require.NotNil(t, stored.SavedAt)
	require.False(t, fetched.Load())
}

func TestBookmarkLinkToolRejectsASourceThatCannotAcceptABookmark(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, sources, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("should not fetch")
	})}))
	fx := sourcefix.New(t, pool)
	pushSrc := fx.Push("Workflow")
	rssSrc := fx.RSS("News", "https://example.test/rss")
	manual, err := sources.GetManual(ctx)
	require.NoError(t, err)
	_, err = sources.DeactivateSource(ctx, pushSrc.ID)
	require.NoError(t, err)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))

	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "missing", source: "00000000-0000-4000-8000-000000000099", want: "not found"},
		{name: "inactive push", source: pushSrc.ID.String(), want: "deactivated"},
		{name: "rss", source: rssSrc.ID.String(), want: "Push Source"},
		{name: "manual", source: manual.ID.String(), want: "Push Source"},
		{name: "not a uuid", source: "not-a-uuid", want: "sourceId must be a UUID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      "bookmark_link",
				Arguments: map[string]any{"link": "https://example.test/" + tc.name, "sourceId": tc.source},
			})
			require.NoError(t, err)

			// Assert
			require.Contains(t, mcptest.ErrorText(t, result), tc.want)
		})
	}
}

type bookmarkLinkOut struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Link    string `json:"link"`
	Created bool   `json:"created"`
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBookmarkLinkToolCanCreateAnUnsavedEntryWithOverrides(t *testing.T) {
	// Arrange
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<title>Fetched</title>`)
	}))
	t.Cleanup(srv.Close)
	entries, _, pool := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(srv.Client()))
	pushSrc := sourcefix.New(t, pool).Push("Daily briefing")
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	tool := mcptest.RequireTool(t, session, "bookmark_link")
	schema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	require.Contains(t, string(schema), `"markSaved"`)
	require.Contains(t, string(schema), `defaults to true`)
	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "bookmark_link", Arguments: map[string]any{"link": srv.URL + "/article", "sourceId": pushSrc.ID.String(), "title": "Caller title", "description": "Caller summary", "markSaved": false}})
	// Assert
	require.NoError(t, err)
	require.False(t, result.IsError)
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, result)
	require.True(t, out.Created)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Equal(t, pushSrc.ID, stored.SourceID)
	require.Equal(t, "Caller title", stored.Title)
	require.Equal(t, "Caller summary", stored.Description)
	require.Nil(t, stored.SavedAt)
}

func TestBookmarkLinkToolWithoutMarkSavedKeepsSavedDuplicate(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, _ := newEntryService(t)
	entries.SetPageMetadata(pagemeta.New(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("timeout") })}))
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	link := "https://example.test/saved"
	first, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "bookmark_link", Arguments: map[string]any{"link": link}})
	require.NoError(t, err)
	require.False(t, first.IsError)
	original := mcptest.DecodeOutput[bookmarkLinkOut](t, first)
	before, err := entries.GetEntry(ctx, uuid.MustParse(original.ID))
	require.NoError(t, err)
	require.NotNil(t, before.SavedAt)
	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "bookmark_link", Arguments: map[string]any{"link": link, "markSaved": false, "title": "Updated title"}})
	// Assert
	require.NoError(t, err)
	require.False(t, result.IsError)
	out := mcptest.DecodeOutput[bookmarkLinkOut](t, result)
	require.False(t, out.Created)
	require.Equal(t, original.ID, out.ID)
	stored, err := entries.GetEntry(ctx, uuid.MustParse(out.ID))
	require.NoError(t, err)
	require.Equal(t, before.SavedAt, stored.SavedAt)
	require.Equal(t, "Updated title", stored.Title)
}
