//go:build integration
// +build integration

package mcp_test

import (
	"context"
	"testing"
	"time"

	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestSelectionToolsExposeReadOnlyResultsAndValidation(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, pool := newEntryService(t)
	sf := sourcefix.New(t, pool)
	src := sf.Push("Reports")
	empty := sf.DeactivatedPush("Empty")
	created, err := entries.SubmitToPushSource(ctx, entrysvc.SubmitToPushSourceInput{SourceID: src.ID, Title: "Report", Body: "Content"})
	require.NoError(t, err)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	mcptest.RequireTool(t, session, "pick_entries")
	mcptest.RequireTool(t, session, "list_source_entry_counts")
	args := map[string]any{"start": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "end": time.Now().Add(time.Hour).UTC().Format(time.RFC3339), "count": 10, "sourceIds": []string{src.ID.String(), empty.ID.String(), src.ID.String()}}
	// Act
	pick, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "pick_entries", Arguments: args})
	require.NoError(t, err)
	require.False(t, pick.IsError)
	var out struct {
		Entries       []queryEntry `json:"entries"`
		ReturnedCount int          `json:"returnedCount"`
	}
	out = mcptest.DecodeOutput[struct {
		Entries       []queryEntry `json:"entries"`
		ReturnedCount int          `json:"returnedCount"`
	}](t, pick)
	// Assert
	require.Equal(t, 1, out.ReturnedCount)
	require.Equal(t, created.Entry.ID.String(), out.Entries[0].ID)
	delete(args, "count")
	counts, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_source_entry_counts", Arguments: args})
	require.NoError(t, err)
	require.False(t, counts.IsError)
	c := mcptest.DecodeOutput[struct {
		Sources []struct {
			SourceID string `json:"sourceId"`
			Count    int    `json:"count"`
		} `json:"sources"`
	}](t, counts)
	require.Len(t, c.Sources, 2)
	for _, s := range c.Sources {
		if s.SourceID == empty.ID.String() {
			require.Zero(t, s.Count)
		}
	}
	persisted, err := entries.GetEntry(ctx, created.Entry.ID)
	require.NoError(t, err)
	require.Nil(t, persisted.ReadAt)
	require.Nil(t, persisted.SavedAt)
	args["sourceIds"] = []string{}
	invalid, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_source_entry_counts", Arguments: args})
	require.NoError(t, err)
	require.Contains(t, mcptest.ErrorText(t, invalid), "empty")
}

func TestSelectionToolsRejectInvalidRequests(t *testing.T) {
	// Arrange
	ctx := context.Background()
	entries, _, _ := newEntryService(t)
	session := mcptest.Connect(t, entrymcp.NewHandler(entries))
	valid := map[string]any{"start": "2025-01-01T00:00:00Z", "end": "2025-01-02T00:00:00Z"}
	cases := []struct {
		name    string
		args    map[string]any
		message string
	}{
		{"pick_entries", map[string]any{"start": "2025-01-01T00:00:00", "end": "2025-01-02T00:00:00Z", "count": 1}, "start"},
		{"pick_entries", map[string]any{"start": valid["end"], "end": valid["start"], "count": 1}, "start"},
		{"pick_entries", map[string]any{"start": valid["start"], "end": valid["end"], "count": 101}, "count"},
		{"pick_entries", map[string]any{"start": valid["start"], "end": valid["end"], "count": 1, "sourceIds": []string{"00000000-0000-0000-0000-000000000001"}}, "unknown"},
		{"list_source_entry_counts", map[string]any{"start": valid["start"], "end": valid["end"], "pageSize": 0}, "pageSize"},
	}
	for _, tc := range cases {
		t.Run(tc.name+tc.message, func(t *testing.T) {
			// Act
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			// Assert
			require.NoError(t, err)
			require.Contains(t, mcptest.ErrorText(t, result), tc.message)
		})
	}
}
