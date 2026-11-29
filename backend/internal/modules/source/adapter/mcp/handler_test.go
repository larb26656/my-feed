package mcp_test

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

func TestListPushSourcesReturnsActiveNamesAndIDs(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool, session := newSourceMCP(t)
	fx := sourcefix.New(t, pool)
	daily := fx.Push("Daily news")
	releases := fx.Push("Release notes")
	paused := fx.DeactivatedPush("Paused workflow")
	_ = fx.RSS("News feed", "https://example.test/rss")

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
	reactivateSource(t, pool, paused.ID)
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

type pushSourceOut struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type listPushSourcesOut struct {
	Sources []pushSourceOut `json:"sources"`
}
