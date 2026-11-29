// Package fx declares Auth composition providers and HTTP activation for Uber Fx.
package fx

import (
	"go.uber.org/fx"

	authhttp "github.com/larb26656/my-feed/backend/internal/modules/auth/adapter/http"
	authsqlite "github.com/larb26656/my-feed/backend/internal/modules/auth/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/auth/repository"
	authsvc "github.com/larb26656/my-feed/backend/internal/modules/auth/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
)

// Module provides Auth persistence and the HTTP handler without mounting routes.
// Concrete *authsvc.Service stays private. The composition root must Provide authsvc.Config.
var Module = fx.Module("auth",
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		authsvc.New,
		fx.Private,
	),
	fx.Provide(authhttp.NewHandler),
)

// HTTP mounts auth routes on the public API group. Include explicitly.
var HTTP = fx.Module("auth.http",
	fx.Invoke(registerHTTP),
)

func provideRepository(pool *database.Pool) *authsqlite.Repository {
	return authsqlite.NewRepository(pool)
}

func registerHTTP(h *authhttp.Handler, api httpfx.PublicAPI) {
	h.RegisterRoutes(api.Group("/auth"))
}
