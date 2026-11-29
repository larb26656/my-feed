package mcp_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	sourcemcp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/mcp"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/testkit"
)

func TestListPushSourcesReturnsActiveNamesAndIDs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	sources := newSourceService(t)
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

	session := connectSourceMCP(t, sources)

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

func connectSourceMCP(t *testing.T, sources *sourcesvc.Service) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "my-feed", Version: "v1.0.0"}, nil)
	sourcemcp.RegisterTools(server, sources)
	httpServer := httptest.NewServer(sourcemcp.NewStreamableHandler(server))
	t.Cleanup(httpServer.Close)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: httpServer.URL}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func newSourceService(t *testing.T) *sourcesvc.Service {
	t.Helper()
	pool := testkit.NewDatabase(t)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool.DB))
	registry, err := typesvc.New(rss.Definition(nil), push.Definition())
	require.NoError(t, err)
	sources.SetSourceTypes(registry)
	_, err = sources.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	return sources
}

type pushSourceOut struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type listPushSourcesOut struct {
	Sources []pushSourceOut `json:"sources"`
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
