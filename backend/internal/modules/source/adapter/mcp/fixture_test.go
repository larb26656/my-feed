package mcp_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcemcp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/mcp"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

// newSourceMCP composes Source MCP via production providers and named MCP
// activation. Entry module is included only to provide the shared MCP server;
// Entry tools stay inactive. Auth stays off.
func newSourceMCP(t testing.TB) (*database.Pool, *mcp.ClientSession) {
	t.Helper()
	var server *mcp.Server
	app := fxtest.NewApp(t,
		fxtest.HarnessDefinitions(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		sourcefx.MCP,
		fx.Populate(&server),
	)
	require.NotNil(t, server)
	return app.Pool(), mcptest.Connect(t, sourcemcp.NewStreamableHandler(server))
}

func reactivateSource(t testing.TB, pool *database.Pool, id uuid.UUID) {
	t.Helper()
	repo := sourcefix.New(t, pool).Repo()
	ctx := context.Background()
	src, err := repo.GetSourceByID(ctx, id)
	require.NoError(t, err)
	require.NoError(t, src.Reactivate())
	require.NoError(t, repo.UpdateSource(ctx, src))
}
