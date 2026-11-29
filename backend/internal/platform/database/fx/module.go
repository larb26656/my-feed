// Package fx declares platform database composition for Uber Fx.
package fx

import (
	"context"

	"go.uber.org/fx"

	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

// Path is the SQLite database file path for the process or test.
type Path string

// Module provides the SQLite pool and Transactor binding. Pool close runs on stop.
// The composition root must Supply or Provide Path.
var Module = fx.Module("platform.database",
	fx.Provide(
		newPool,
		fx.Annotate(asTransactor, fx.As(new(database.Transactor))),
	),
	fx.Invoke(registerPoolClose),
)

func newPool(path Path) (*database.Pool, error) {
	return database.NewPool(context.Background(), string(path))
}

func asTransactor(pool *database.Pool) database.Transactor { return pool }

func registerPoolClose(lc fx.Lifecycle, pool *database.Pool) {
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error { return pool.Close() },
	})
}
