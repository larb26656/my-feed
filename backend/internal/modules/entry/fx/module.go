// Package fx declares Entry composition providers and HTTP activation for Uber Fx.
//
// Domain, service, repository, and adapter packages stay Fx-free; only this
// composition package imports go.uber.org/fx.
package fx

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	entryhttp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/http"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

// Module provides Entry persistence and the HTTP handler without mounting routes.
// Concrete *entrysvc.Service stays private.
var Module = fx.Module("entry",
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		entrysvc.New,
		fx.Private,
	),
	fx.Provide(entryhttp.NewHandler),
)

// HTTP mounts Entry and Feed routes on the shared Gin engine. Include this
// option explicitly; registering Module alone does not activate HTTP.
var HTTP = fx.Module("entry.http",
	fx.Invoke(registerHTTP),
)

func provideRepository(pool *database.Pool) *entrysqlite.Repository {
	return entrysqlite.NewRepository(pool)
}

func registerHTTP(h *entryhttp.Handler, r *gin.Engine) {
	api := r.Group("/api/v1")
	h.RegisterRoutes(api.Group("/entries"))
	h.RegisterFeedRoutes(api)
}
