package mcp_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entrydomain "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	entryfix "github.com/larb26656/my-feed/backend/internal/testkit/entry"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
	mcptest "github.com/larb26656/my-feed/backend/internal/testkit/mcp"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
)

// newEntryMCP composes Entry MCP via production providers and named MCP
// activation. Auth stays off; Bootstrap owns combined MCP+auth assembly.
func newEntryMCP(t testing.TB) (*database.Pool, *mcp.ClientSession) {
	t.Helper()
	var server *mcp.Server
	app := fxtest.NewApp(t,
		fxtest.HarnessDefinitions(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		entryfx.MCP,
		fx.Populate(&server),
	)
	require.NotNil(t, server)
	return app.Pool(), mcptest.Connect(t, entrymcp.NewStreamableHandler(server))
}

func getEntry(t testing.TB, pool *database.Pool, id uuid.UUID) *entrydomain.Entry {
	t.Helper()
	stored, err := entryfix.New(t, pool).Repo().GetEntryByID(context.Background(), id)
	require.NoError(t, err)
	return stored
}

func markEntryReadAndSaved(t testing.TB, pool *database.Pool, id uuid.UUID) (readAt, savedAt time.Time) {
	t.Helper()
	repo := entryfix.New(t, pool).Repo()
	ctx := context.Background()
	e, err := repo.GetEntryByID(ctx, id)
	require.NoError(t, err)
	now := time.Now().UTC()
	e.MarkRead(now)
	e.MarkSaved(now)
	updated, err := repo.UpdateEntry(ctx, e)
	require.NoError(t, err)
	require.NotNil(t, updated.ReadAt)
	require.NotNil(t, updated.SavedAt)
	return *updated.ReadAt, *updated.SavedAt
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

func deactivateSource(t testing.TB, pool *database.Pool, id uuid.UUID) {
	t.Helper()
	repo := sourcefix.New(t, pool).Repo()
	ctx := context.Background()
	src, err := repo.GetSourceByID(ctx, id)
	require.NoError(t, err)
	require.NoError(t, src.Deactivate())
	require.NoError(t, repo.UpdateSource(ctx, src))
}

func manualSourceID(t testing.TB, pool *database.Pool) uuid.UUID {
	t.Helper()
	manual, err := sourcefix.New(t, pool).Repo().GetManualSource(context.Background())
	require.NoError(t, err)
	return manual.ID
}
