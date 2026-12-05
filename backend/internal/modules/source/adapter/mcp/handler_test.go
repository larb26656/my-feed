package mcp_test

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	sourcemcp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/mcp"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

func TestListPushSourcesReturnsActiveNamesAndIDs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	sources, pool := newSourceService(t)
	fx := sourcefix.New(t, pool)
	daily := fx.Push("Daily news")
	releases := fx.Push("Release notes")
	paused := fx.Push("Paused workflow")
	_ = fx.RSS("News feed", "https://example.test/rss")
	_, err := sources.DeactivateSource(ctx, paused.ID)
	require.NoError(t, err)

	server := mcp.NewServer(&mcp.Implementation{Name: "my-feed", Version: "v1.0.0"}, nil)
	sourcemcp.RegisterTools(server, sources)
	session := mcptest.Connect(t, sourcemcp.NewStreamableHandler(server))

	// Act
	listed, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_push_sources"})
	require.NoError(t, err)
	require.False(t, listed.IsError)

	// Assert: active Push Sources only; excludes deactivated and non-push.
	out := mcptest.DecodeOutput[listPushSourcesOut](t, listed)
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
	restored := mcptest.DecodeOutput[listPushSourcesOut](t, again)
	require.ElementsMatch(t, []pushSourceOut{
		{ID: daily.ID.String(), Name: "Daily news"},
		{ID: releases.ID.String(), Name: "Release notes"},
		{ID: paused.ID.String(), Name: "Paused workflow"},
	}, restored.Sources)
}

func newSourceService(t *testing.T) (*sourcesvc.Service, *database.Pool) {
	t.Helper()
	pool := testkit.NewDatabase(t)
	sources := sourcesvc.New(sourcesqlite.NewRepository(pool), pool)
	registry, err := typesvc.New(rss.Definition(nil), push.Definition())
	require.NoError(t, err)
	sources.SetSourceTypes(registry)
	_, err = sources.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	return sources, pool
}

type pushSourceOut struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type listPushSourcesOut struct {
	Sources []pushSourceOut `json:"sources"`
}
