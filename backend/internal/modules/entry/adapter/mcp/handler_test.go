package mcp_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/testkit"
)

func TestSaveLinkToolRecordsEntryWithoutMarkingSaved(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _ := newEntryService(t)
	session := connectMCP(t, entries)

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(tools.Tools), 1)
	var saveLink *mcp.Tool
	for _, tool := range tools.Tools {
		if tool.Name == "save_link" {
			saveLink = tool
			break
		}
	}
	require.NotNil(t, saveLink)
	rawSchema, err := json.Marshal(saveLink.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	require.ElementsMatch(t, []string{"title"}, schema.Required)
	for _, field := range []string{"thumbnail", "publishedAt"} {
		require.JSONEq(t, `{"description":"`+map[string]string{"thumbnail": "Optional thumbnail URL", "publishedAt": "Optional source-published time (RFC3339)"}[field]+`","anyOf":[{"type":"null"},{"type":"string"}]}`, string(schema.Properties[field]))
	}

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "save_link",
		Arguments: map[string]any{
			"title":       "Example Article",
			"link":        "https://example.test/article",
			"thumbnail":   nil,
			"publishedAt": nil,
		},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := decodeToolOutput[saveLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, "Example Article", out.Title)
	require.Equal(t, "https://example.test/article", out.Link)
	id, err := uuid.Parse(out.ID)
	require.NoError(t, err)

	stored, err := entries.GetEntry(ctx, id)
	require.NoError(t, err)
	require.Nil(t, stored.SavedAt)

	// Act: record the same link again
	refreshed, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "save_link",
		Arguments: map[string]any{
			"title": "Example Article Updated",
			"link":  "https://example.test/article",
		},
	})
	require.NoError(t, err)
	require.False(t, refreshed.IsError)

	// Assert
	again := decodeToolOutput[saveLinkOut](t, refreshed)
	require.False(t, again.Created)
	require.Equal(t, out.ID, again.ID)
	require.Equal(t, "Example Article Updated", again.Title)
}

func TestListPushSourcesReturnsActiveNamesAndIDs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, sources := newEntryService(t)
	daily, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Daily news", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	releases, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Release notes", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	paused, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Paused workflow", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	_, err = sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "News feed", Type: "rss", Config: map[string]any{"url": "https://example.test/rss"}})
	require.NoError(t, err)
	_, err = sources.DeactivateSource(ctx, paused.ID)
	require.NoError(t, err)

	session := connectMCP(t, entries)

	// Act
	listed, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_push_sources"})
	require.NoError(t, err)
	require.False(t, listed.IsError)

	// Assert: active Push Sources only; excludes deactivated and non-push.
	out := decodeToolOutput[listPushSourcesOut](t, listed)
	require.ElementsMatch(t, []pushSourceOut{
		{ID: daily.ID.String(), Name: "Daily news"},
		{ID: releases.ID.String(), Name: "Release notes"},
	}, out.Sources)

	// Act: reactivation restores discovery.
	_, err = sources.ReactivateSource(ctx, paused.ID)
	require.NoError(t, err)
	again, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_push_sources"})
	require.NoError(t, err)
	require.False(t, again.IsError)

	// Assert
	restored := decodeToolOutput[listPushSourcesOut](t, again)
	require.ElementsMatch(t, []pushSourceOut{
		{ID: daily.ID.String(), Name: "Daily news"},
		{ID: releases.ID.String(), Name: "Release notes"},
		{ID: paused.ID.String(), Name: "Paused workflow"},
	}, restored.Sources)
}

func TestSubmitToPushSourceToolCreatesEntryWithSameFieldsAsHTTP(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, sources := newEntryService(t)
	dest, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Daily briefing", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	session := connectMCP(t, entries)

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	var submit *mcp.Tool
	for _, tool := range tools.Tools {
		if tool.Name == "submit_to_push_source" {
			submit = tool
			break
		}
	}
	require.NotNil(t, submit)
	rawSchema, err := json.Marshal(submit.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	require.ElementsMatch(t, []string{"sourceId", "title"}, schema.Required)
	for _, field := range []string{"sourceId", "title", "link", "description", "body"} {
		require.Contains(t, schema.Properties, field)
	}

	// Act
	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    dest.ID.String(),
			"title":       "Briefing",
			"description": "Today's summary",
			"link":        "https://example.test/briefing",
			"body":        "## Hello",
		},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)

	// Assert
	out := decodeToolOutput[submitPushOut](t, created)
	require.Equal(t, "created", out.Outcome)
	id, err := uuid.Parse(out.ID)
	require.NoError(t, err)
	stored, err := entries.GetEntry(ctx, id)
	require.NoError(t, err)
	require.Equal(t, dest.ID, stored.SourceID)
	require.Equal(t, "Briefing", stored.Title)
	require.Equal(t, "https://example.test/briefing", stored.Link)
	require.Equal(t, "Today's summary", stored.Description)
	require.Equal(t, "## Hello", stored.Body)
}

func TestSubmitToPushSourceRejectsMissingInactiveAndNonPushDestinations(t *testing.T) {
	ctx := context.Background()
	entries, sources := newEntryService(t)
	pushSrc, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Workflow", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	rssSrc, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "News", Type: "rss", Config: map[string]any{"url": "https://example.test/rss"}})
	require.NoError(t, err)
	manual, err := sources.GetManual(ctx)
	require.NoError(t, err)
	_, err = sources.DeactivateSource(ctx, pushSrc.ID)
	require.NoError(t, err)
	session := connectMCP(t, entries)

	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "missing", source: "00000000-0000-4000-8000-000000000099", want: "not found"},
		{name: "inactive push", source: pushSrc.ID.String(), want: "deactivated"},
		{name: "rss", source: rssSrc.ID.String(), want: "Push Source"},
		{name: "manual", source: manual.ID.String(), want: "Push Source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name: "submit_to_push_source",
				Arguments: map[string]any{
					"sourceId": tc.source,
					"title":    "X",
					"link":     "https://example.test/" + tc.name,
				},
			})
			require.NoError(t, err)
			require.True(t, result.IsError)
			require.Contains(t, toolErrorText(t, result), tc.want)
		})
	}

	_, err = sources.ReactivateSource(ctx, pushSrc.ID)
	require.NoError(t, err)
	resumed, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId": pushSrc.ID.String(),
			"title":    "Resumed",
			"link":     "https://example.test/resumed",
		},
	})
	require.NoError(t, err)
	require.False(t, resumed.IsError)
	require.Equal(t, "created", decodeToolOutput[submitPushOut](t, resumed).Outcome)
}

func TestSubmitToPushSourceDuplicateURLReturnsAlreadyExists(t *testing.T) {
	ctx := context.Background()
	entries, sources := newEntryService(t)
	owner, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Owner", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	other, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Other", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	session := connectMCP(t, entries)

	original, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    owner.ID.String(),
			"title":       "Original",
			"description": "Keep me",
			"link":        "https://example.test/shared",
		},
	})
	require.NoError(t, err)
	require.False(t, original.IsError)
	first := decodeToolOutput[submitPushOut](t, original)
	require.Equal(t, "created", first.Outcome)

	sameSource, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    owner.ID.String(),
			"title":       "Changed",
			"description": "Should not apply",
			"link":        "https://example.test/shared",
		},
	})
	require.NoError(t, err)
	require.False(t, sameSource.IsError)
	dup := decodeToolOutput[submitPushOut](t, sameSource)
	require.Equal(t, "already_exists", dup.Outcome)
	require.Equal(t, first.ID, dup.ID)
	require.Equal(t, "Original", dup.Title)
	require.Equal(t, "Keep me", dup.Description)

	otherPush, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId": other.ID.String(),
			"title":    "From other",
			"link":     "https://example.test/shared",
		},
	})
	require.NoError(t, err)
	require.False(t, otherPush.IsError)
	cross := decodeToolOutput[submitPushOut](t, otherPush)
	require.Equal(t, "already_exists", cross.Outcome)
	require.Equal(t, first.ID, cross.ID)

	stored, err := entries.GetEntry(ctx, uuid.MustParse(first.ID))
	require.NoError(t, err)
	require.Equal(t, "Original", stored.Title)
	require.Equal(t, "Keep me", stored.Description)
	require.Equal(t, owner.ID, stored.SourceID)
}

func TestSubmitToPushSourceLinklessCreatesSeparateEntries(t *testing.T) {
	ctx := context.Background()
	entries, sources := newEntryService(t)
	dest, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Daily", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	session := connectMCP(t, entries)
	args := map[string]any{
		"sourceId":    dest.ID.String(),
		"title":       "Report",
		"description": "Same shape",
		"body":        "## Same markdown",
	}

	first, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "submit_to_push_source", Arguments: args})
	require.NoError(t, err)
	require.False(t, first.IsError)
	second, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "submit_to_push_source", Arguments: args})
	require.NoError(t, err)
	require.False(t, second.IsError)

	a := decodeToolOutput[submitPushOut](t, first)
	b := decodeToolOutput[submitPushOut](t, second)
	require.Equal(t, "created", a.Outcome)
	require.Equal(t, "created", b.Outcome)
	require.NotEqual(t, a.ID, b.ID)
}

func TestSubmitToPushSourceRequiresBodyOrURL(t *testing.T) {
	ctx := context.Background()
	entries, sources := newEntryService(t)
	dest, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Needs content", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	session := connectMCP(t, entries)

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    dest.ID.String(),
			"title":       "Empty",
			"description": "No content",
		},
	})
	require.NoError(t, err)
	require.True(t, result.IsError)
	require.Contains(t, toolErrorText(t, result), "body or link")
}

func TestReplaceEntryBodyToolReplacesMarkdownAndPreservesState(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, sources := newEntryService(t)
	dest, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "Reports", Type: "push", Config: map[string]any{}})
	require.NoError(t, err)
	session := connectMCP(t, entries)

	tools, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	var replace *mcp.Tool
	for _, tool := range tools.Tools {
		if tool.Name == "replace_entry_body" {
			replace = tool
			break
		}
	}
	require.NotNil(t, replace)
	rawSchema, err := json.Marshal(replace.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	require.ElementsMatch(t, []string{"entryId", "body"}, schema.Required)
	for _, field := range []string{"entryId", "body"} {
		require.Contains(t, schema.Properties, field)
	}

	created, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    dest.ID.String(),
			"title":       "Keep title",
			"description": "Keep description",
			"link":        "https://example.test/keep",
			"body":        "# Before",
		},
	})
	require.NoError(t, err)
	require.False(t, created.IsError)
	entryID := uuid.MustParse(decodeToolOutput[submitPushOut](t, created).ID)

	read, err := entries.MarkEntryRead(ctx, entryID)
	require.NoError(t, err)
	saved, err := entries.MarkEntrySaved(ctx, entryID)
	require.NoError(t, err)
	require.NotNil(t, read.ReadAt)
	require.NotNil(t, saved.SavedAt)

	// Act
	replaced, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": entryID.String(),
			"body":    "## Revised\n\nNew content.",
		},
	})
	require.NoError(t, err)
	require.False(t, replaced.IsError)

	// Assert: revised body readable; identity, metadata, read/Saved preserved.
	out := decodeToolOutput[replaceBodyOut](t, replaced)
	require.Equal(t, entryID.String(), out.ID)
	require.Equal(t, "## Revised\n\nNew content.", out.Body)

	stored, err := entries.GetEntry(ctx, entryID)
	require.NoError(t, err)
	require.Equal(t, dest.ID, stored.SourceID)
	require.Equal(t, "Keep title", stored.Title)
	require.Equal(t, "https://example.test/keep", stored.Link)
	require.Equal(t, "Keep description", stored.Description)
	require.Equal(t, "## Revised\n\nNew content.", stored.Body)
	require.Equal(t, *read.ReadAt, *stored.ReadAt)
	require.Equal(t, *saved.SavedAt, *stored.SavedAt)
}

func TestReplaceEntryBodyToolWorksForAnySource(t *testing.T) {
	ctx := context.Background()
	entries, sources := newEntryService(t)
	rssSrc, err := sources.CreateSource(ctx, sourcesvc.CreateSourceInput{Name: "News", Type: "rss", Config: map[string]any{"url": "https://example.test/rss"}})
	require.NoError(t, err)
	ingested, err := entries.IngestEntry(ctx, entrysvc.IngestEntryInput{
		SourceID:    rssSrc.ID,
		Title:       "Fetched",
		Link:        "https://example.test/fetched",
		Description: "From feed",
	})
	require.NoError(t, err)
	require.Empty(t, ingested.Entry.Body)
	session := connectMCP(t, entries)

	replaced, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": ingested.Entry.ID.String(),
			"body":    "# Added later",
		},
	})
	require.NoError(t, err)
	require.False(t, replaced.IsError)

	out := decodeToolOutput[replaceBodyOut](t, replaced)
	require.Equal(t, ingested.Entry.ID.String(), out.ID)
	require.Equal(t, "# Added later", out.Body)

	stored, err := entries.GetEntry(ctx, ingested.Entry.ID)
	require.NoError(t, err)
	require.Equal(t, rssSrc.ID, stored.SourceID)
	require.Equal(t, "Fetched", stored.Title)
	require.Equal(t, "https://example.test/fetched", stored.Link)
	require.Equal(t, "# Added later", stored.Body)
}

func TestReplaceEntryBodyToolRejectsMissingAndInvalidEntryIDs(t *testing.T) {
	ctx := context.Background()
	entries, _ := newEntryService(t)
	session := connectMCP(t, entries)

	missing, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": "00000000-0000-4000-8000-000000000099",
			"body":    "# Missing",
		},
	})
	require.NoError(t, err)
	require.True(t, missing.IsError)
	require.Contains(t, toolErrorText(t, missing), "not found")

	invalid, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": "not-a-uuid",
			"body":    "# Bad",
		},
	})
	require.NoError(t, err)
	require.True(t, invalid.IsError)
	require.Contains(t, toolErrorText(t, invalid), "entryId")
}

func connectMCP(t *testing.T, entries *entrysvc.Service) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	httpServer := httptest.NewServer(entrymcp.NewHandler(entries))
	t.Cleanup(httpServer.Close)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: httpServer.URL}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func newEntryService(t *testing.T) (*entrysvc.Service, *sourcesvc.Service) {
	t.Helper()
	pool := testkit.NewDatabase(t)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool.DB))
	registry, err := typesvc.New(rss.Definition(nil), push.Definition())
	require.NoError(t, err)
	sources.SetSourceTypes(registry)
	_, err = sources.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	return entrysvc.New(entrysqlite.NewRepository(pool.DB), sources), sources
}

type saveLinkOut struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Link    string `json:"link"`
	Created bool   `json:"created"`
}

type pushSourceOut struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type listPushSourcesOut struct {
	Sources []pushSourceOut `json:"sources"`
}

type submitPushOut struct {
	Outcome     string `json:"outcome"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Link        string `json:"link"`
	Description string `json:"description"`
	Body        string `json:"body"`
}

type replaceBodyOut struct {
	ID   string `json:"id"`
	Body string `json:"body"`
}

func decodeToolOutput[T any](t *testing.T, result *mcp.CallToolResult) T {
	t.Helper()
	require.NotNil(t, result.StructuredContent)
	raw, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var out T
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func toolErrorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	require.True(t, result.IsError)
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	return text.Text
}
