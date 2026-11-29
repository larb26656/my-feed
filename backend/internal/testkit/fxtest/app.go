// Package fxtest builds Fx apps for HTTP integration tests.
//
// Baseline wiring is temp SQLite with production migrations, a Gin engine, and
// deterministic pool cleanup. Tests pass the modules and activations each
// scenario needs; httptest against Engine() — no TCP listen.
package fxtest

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	uberfxtest "go.uber.org/fx/fxtest"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit"
)

// App is a started Fx application with the Gin engine available for httptest.
type App struct {
	engine *gin.Engine
	pool   *database.Pool
}

// Engine returns the Gin engine mounted by the composition (no TCP listen).
func (a *App) Engine() *gin.Engine { return a.engine }

// Pool returns the test database pool when a scenario needs direct Arrange access.
func (a *App) Pool() *database.Pool { return a.pool }

// DB returns the underlying *sql.DB for Arrange helpers that set timestamps.
func (a *App) DB() *sql.DB { return a.pool.DB }

// NewApp starts an Fx app with temp SQLite, production migrations, Gin, and
// cleanup. Extra options typically list feature modules and HTTP activations.
func NewApp(t testing.TB, opts ...fx.Option) *App {
	t.Helper()
	var engine *gin.Engine
	var pool *database.Pool
	uberfxtest.New(t,
		append([]fx.Option{
			fx.NopLogger,
			platform(t),
			fx.Populate(&engine, &pool),
		}, opts...)...,
	)
	require.NotNil(t, engine)
	require.NotNil(t, pool)
	return &App{engine: engine, pool: pool}
}

// ValidationPlatform supplies typed constructors for fx.ValidateApp without
// opening a real database.
func ValidationPlatform() fx.Option {
	return fx.Options(
		fx.NopLogger,
		fx.Provide(
			func() (*database.Pool, error) { return nil, nil },
			fx.Annotate(func(p *database.Pool) database.Transactor { return p }, fx.As(new(database.Transactor))),
			httpx.NewRouter,
			func() filefx.UploadsDir { return "uploads" },
			func() []typeapi.Definition { return nil },
		),
		httpfx.OpenAPIGroups,
	)
}

// PoCGraph is the Entry ← Source composition used with ValidateApp.
// File and sourcetype modules supply Source constructor ports.
func PoCGraph() []fx.Option {
	return []fx.Option{
		ValidationPlatform(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		entryfx.Module,
		entryfx.HTTP,
	}
}

func platform(t testing.TB) fx.Option {
	return fx.Options(
		fx.Provide(
			func() *database.Pool {
				pool, err := database.NewPool(context.Background(), filepath.Join(t.TempDir(), "test.db"))
				require.NoError(t, err)
				testkit.Migrate(t, pool.DB)
				return pool
			},
			fx.Annotate(func(p *database.Pool) database.Transactor { return p }, fx.As(new(database.Transactor))),
			httpx.NewRouter,
			func() filefx.UploadsDir { return filefx.UploadsDir(t.TempDir()) },
			func() []typeapi.Definition { return nil },
		),
		httpfx.OpenAPIGroups,
		fx.Invoke(func(lc fx.Lifecycle, pool *database.Pool) {
			lc.Append(fx.Hook{
				OnStop: func(context.Context) error { return pool.Close() },
			})
		}),
	)
}
