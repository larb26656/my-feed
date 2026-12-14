package bootstrap_test

import (
	"net/http/httptest"
	"testing"

	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	"github.com/stretchr/testify/require"
)

func TestMCPListsAllRegisteredTools(t *testing.T) {
	// Arrange: production wiring registers Source and Entry tools on one /mcp server.
	app := newTestApp(t, "mcp-secret")
	defer app.Close()
	httpServer := httptest.NewServer(app.Router)
	t.Cleanup(httpServer.Close)
	session := mcptest.ConnectURL(t, httpServer.URL+"/mcp", "mcp-secret")

	// Act
	names := mcptest.ToolNames(t, session)

	// Assert: combined registration exposes every tool (module MCP fixtures mount subsets).
	require.ElementsMatch(t, []string{
		"list_entries",
		"pick_entries",
		"list_source_entry_counts",
		"get_entry",
		"save_link",
		"bookmark_link",
		"list_push_sources",
		"submit_to_push_source",
		"replace_entry_body",
	}, names)
}
