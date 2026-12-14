//go:build integration
// +build integration

package mcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type queryEntry struct {
	ID       string  `json:"id"`
	SourceID string  `json:"sourceId"`
	Body     *string `json:"body"`
}
type queryPage struct {
	Entries    []queryEntry `json:"entries"`
	PageSize   int          `json:"pageSize"`
	NextCursor *string      `json:"nextCursor"`
}

func TestListEntriesFiltersAndContinuesWithCursor(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, pool := newEntryService(t)
	source := sourcefix.New(t, pool).Push("Reports")
	for _, title := range []string{"First", "Second"} {
		_, err := entries.SubmitToPushSource(ctx, entrysvc.SubmitToPushSourceInput{SourceID: source.ID, Title: title, Body: "Content"})
		require.NoError(t, err)
	}
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	tool := mcptest.RequireTool(t, session, "list_entries")
	raw, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(raw, &schema))
	for _, field := range []string{"sourceId", "unread", "savedOnly", "pageSize", "cursor", "createdAtSort", "publishedAtSort", "savedAtSort"} {
		require.Contains(t, schema.Properties, field)
	}
	args := map[string]any{"sourceId": source.ID.String(), "unread": true, "pageSize": 1, "createdAtSort": "asc"}
	// Act
	first, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_entries", Arguments: args})
	require.NoError(t, err)
	require.False(t, first.IsError)
	page := mcptest.DecodeOutput[queryPage](t, first)
	require.Len(t, page.Entries, 1)
	require.NotNil(t, page.NextCursor)
	args["cursor"] = *page.NextCursor
	second, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_entries", Arguments: args})
	require.NoError(t, err)
	require.False(t, second.IsError)
	// Assert
	next := mcptest.DecodeOutput[queryPage](t, second)
	require.Len(t, next.Entries, 1)
	require.NotEqual(t, page.Entries[0].ID, next.Entries[0].ID)
	require.Equal(t, source.ID.String(), next.Entries[0].SourceID)
	require.Nil(t, next.NextCursor)
	args["savedOnly"] = true
	mismatch, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_entries", Arguments: args})
	require.NoError(t, err)
	require.NotEmpty(t, mcptest.ErrorText(t, mismatch))
}

func TestGetEntryReturnsBodyAndRejectsUnknownID(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, pool := newEntryService(t)
	source := sourcefix.New(t, pool).Push("Reports")
	created, err := entries.SubmitToPushSource(ctx, entrysvc.SubmitToPushSourceInput{SourceID: source.ID, Title: "Report", Body: "# Body"})
	require.NoError(t, err)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	mcptest.RequireTool(t, session, "get_entry")
	// Act
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_entry", Arguments: map[string]any{"entryId": created.Entry.ID.String()}})
	require.NoError(t, err)
	require.False(t, result.IsError)
	// Assert
	out := mcptest.DecodeOutput[queryEntry](t, result)
	require.Equal(t, created.Entry.ID.String(), out.ID)
	require.Equal(t, "# Body", *out.Body)
	missing, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_entry", Arguments: map[string]any{"entryId": uuid.NewString()}})
	require.NoError(t, err)
	require.Contains(t, mcptest.ErrorText(t, missing), "not found")
}

func TestListEntriesRejectsInvalidInputs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, _ := newEntryService(t)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	for i, tc := range []struct {
		args    map[string]any
		message string
	}{
		{map[string]any{"pageSize": 0}, "pageSize"}, {map[string]any{"pageSize": 101}, "pageSize"}, {map[string]any{"sourceId": "bad"}, "sourceId"}, {map[string]any{"createdAtSort": "bad"}, "sort"}, {map[string]any{"cursor": "bad"}, "cursor"},
	} {
		t.Run(fmt.Sprintf("%s_%d", tc.message, i), func(t *testing.T) {
			// Act
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_entries", Arguments: tc.args})
			require.NoError(t, err)
			// Assert
			require.Contains(t, mcptest.ErrorText(t, result), tc.message)
		})
	}
}
