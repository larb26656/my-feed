package mcp_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	entrydomain "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	entryfix "github.com/larb26656/my-feed/backend/internal/testkit/entry"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

func TestSaveLinkToolRecordsEntryWithoutMarkingSaved(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)

	saveLink := mcptest.RequireTool(t, session, "save_link")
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
	out := mcptest.DecodeOutput[saveLinkOut](t, created)
	require.True(t, out.Created)
	require.Equal(t, "Example Article", out.Title)
	require.Equal(t, "https://example.test/article", out.Link)
	id, err := uuid.Parse(out.ID)
	require.NoError(t, err)

	stored := getEntry(t, pool, id)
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
	again := mcptest.DecodeOutput[saveLinkOut](t, refreshed)
	require.False(t, again.Created)
	require.Equal(t, out.ID, again.ID)
	require.Equal(t, "Example Article Updated", again.Title)
}

func TestSubmitToPushSourceToolCreatesEntryWithSameFieldsAsHTTP(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	dest := sourcefix.New(t, pool).Push("Daily briefing")

	submit := mcptest.RequireTool(t, session, "submit_to_push_source")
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
	out := mcptest.DecodeOutput[submitPushOut](t, created)
	require.Equal(t, "created", out.Outcome)
	id, err := uuid.Parse(out.ID)
	require.NoError(t, err)
	stored := getEntry(t, pool, id)
	require.Equal(t, dest.ID, stored.SourceID)
	require.Equal(t, "Briefing", stored.Title)
	require.Equal(t, "https://example.test/briefing", stored.Link)
	require.Equal(t, "Today's summary", stored.Description)
	require.Equal(t, "## Hello", stored.Body)
}

func TestSubmitToPushSourceRejectsMissingInactiveAndNonPushDestinations(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	fx := sourcefix.New(t, pool)
	pushSrc := fx.Push("Workflow")
	rssSrc := fx.RSS("News", "https://example.test/rss")
	manualID := manualSourceID(t, pool)
	deactivateSource(t, pool, pushSrc.ID)

	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "missing", source: "00000000-0000-4000-8000-000000000099", want: "not found"},
		{name: "inactive push", source: pushSrc.ID.String(), want: "deactivated"},
		{name: "rss", source: rssSrc.ID.String(), want: "Push Source"},
		{name: "manual", source: manualID.String(), want: "Push Source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name: "submit_to_push_source",
				Arguments: map[string]any{
					"sourceId": tc.source,
					"title":    "X",
					"link":     "https://example.test/" + tc.name,
				},
			})
			require.NoError(t, err)

			// Assert
			require.Contains(t, mcptest.ErrorText(t, result), tc.want)
		})
	}

	// Act: reactivation restores submission.
	reactivateSource(t, pool, pushSrc.ID)
	resumed, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId": pushSrc.ID.String(),
			"title":    "Resumed",
			"link":     "https://example.test/resumed",
		},
	})
	require.NoError(t, err)

	// Assert
	require.False(t, resumed.IsError)
	require.Equal(t, "created", mcptest.DecodeOutput[submitPushOut](t, resumed).Outcome)
}

func TestSubmitToPushSourceDuplicateURLReturnsAlreadyExists(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	fx := sourcefix.New(t, pool)
	owner := fx.Push("Owner")
	other := fx.Push("Other")

	// Act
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
	first := mcptest.DecodeOutput[submitPushOut](t, original)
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

	// Assert
	dup := mcptest.DecodeOutput[submitPushOut](t, sameSource)
	require.Equal(t, "already_exists", dup.Outcome)
	require.Equal(t, first.ID, dup.ID)
	require.Equal(t, "Original", dup.Title)
	require.Equal(t, "Keep me", dup.Description)

	// Act: same link from another Push Source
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

	// Assert
	cross := mcptest.DecodeOutput[submitPushOut](t, otherPush)
	require.Equal(t, "already_exists", cross.Outcome)
	require.Equal(t, first.ID, cross.ID)

	stored := getEntry(t, pool, uuid.MustParse(first.ID))
	require.Equal(t, "Original", stored.Title)
	require.Equal(t, "Keep me", stored.Description)
	require.Equal(t, owner.ID, stored.SourceID)
}

func TestSubmitToPushSourceLinklessCreatesSeparateEntries(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	dest := sourcefix.New(t, pool).Push("Daily")
	args := map[string]any{
		"sourceId":    dest.ID.String(),
		"title":       "Report",
		"description": "Same shape",
		"body":        "## Same markdown",
	}

	// Act
	first, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "submit_to_push_source", Arguments: args})
	require.NoError(t, err)
	require.False(t, first.IsError)
	second, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "submit_to_push_source", Arguments: args})
	require.NoError(t, err)
	require.False(t, second.IsError)

	// Assert
	a := mcptest.DecodeOutput[submitPushOut](t, first)
	b := mcptest.DecodeOutput[submitPushOut](t, second)
	require.Equal(t, "created", a.Outcome)
	require.Equal(t, "created", b.Outcome)
	require.NotEqual(t, a.ID, b.ID)
}

func TestSubmitToPushSourceRequiresBodyOrURL(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	dest := sourcefix.New(t, pool).Push("Needs content")

	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "submit_to_push_source",
		Arguments: map[string]any{
			"sourceId":    dest.ID.String(),
			"title":       "Empty",
			"description": "No content",
		},
	})
	require.NoError(t, err)

	// Assert
	require.Contains(t, mcptest.ErrorText(t, result), "body or link")
}

func TestReplaceEntryBodyToolReplacesMarkdownAndPreservesState(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	dest := sourcefix.New(t, pool).Push("Reports")

	replace := mcptest.RequireTool(t, session, "replace_entry_body")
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
	entryID := uuid.MustParse(mcptest.DecodeOutput[submitPushOut](t, created).ID)

	readAt, savedAt := markEntryReadAndSaved(t, pool, entryID)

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
	out := mcptest.DecodeOutput[replaceBodyOut](t, replaced)
	require.Equal(t, entryID.String(), out.ID)
	require.Equal(t, "## Revised\n\nNew content.", out.Body)

	stored := getEntry(t, pool, entryID)
	require.Equal(t, dest.ID, stored.SourceID)
	require.Equal(t, "Keep title", stored.Title)
	require.Equal(t, "https://example.test/keep", stored.Link)
	require.Equal(t, "Keep description", stored.Description)
	require.Equal(t, "## Revised\n\nNew content.", stored.Body)
	require.Equal(t, readAt, *stored.ReadAt)
	require.Equal(t, savedAt, *stored.SavedAt)
}

func TestReplaceEntryBodyToolWorksForAnySource(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newEntryMCP(t)
	rssSrc := sourcefix.New(t, pool).RSS("News", "https://example.test/rss")
	ingested := entryfix.New(t, pool).Create(rssSrc.ID, entrydomain.EntryMetadata{
		Title:       "Fetched",
		Link:        "https://example.test/fetched",
		Description: "From feed",
	})
	require.Empty(t, ingested.Body)

	// Act
	replaced, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": ingested.ID.String(),
			"body":    "# Added later",
		},
	})
	require.NoError(t, err)
	require.False(t, replaced.IsError)

	// Assert
	out := mcptest.DecodeOutput[replaceBodyOut](t, replaced)
	require.Equal(t, ingested.ID.String(), out.ID)
	require.Equal(t, "# Added later", out.Body)

	stored := getEntry(t, pool, ingested.ID)
	require.Equal(t, rssSrc.ID, stored.SourceID)
	require.Equal(t, "Fetched", stored.Title)
	require.Equal(t, "https://example.test/fetched", stored.Link)
	require.Equal(t, "# Added later", stored.Body)
}

func TestReplaceEntryBodyToolRejectsMissingAndInvalidEntryIDs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	_, session := newEntryMCP(t)

	// Act
	missing, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": "00000000-0000-4000-8000-000000000099",
			"body":    "# Missing",
		},
	})
	require.NoError(t, err)

	// Assert
	require.Contains(t, mcptest.ErrorText(t, missing), "not found")

	// Act
	invalid, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "replace_entry_body",
		Arguments: map[string]any{
			"entryId": "not-a-uuid",
			"body":    "# Bad",
		},
	})
	require.NoError(t, err)

	// Assert
	require.Contains(t, mcptest.ErrorText(t, invalid), "entryId")
}

type saveLinkOut struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Link    string `json:"link"`
	Created bool   `json:"created"`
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
