package bootstrap

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/fx"

	authfx "github.com/larb26656/my-feed/backend/internal/modules/auth/fx"
	authsvc "github.com/larb26656/my-feed/backend/internal/modules/auth/service"
	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	fetchfx "github.com/larb26656/my-feed/backend/internal/modules/fetch/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcelifecyclefx "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/fx"
	sourcebluesky "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/bluesky"
	sourcedevto "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/devto"
	sourcemedium "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/medium"
	sourcepush "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	sourcerss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	sourceyoutube "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/youtube"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/platform/apidocs"
	databasefx "github.com/larb26656/my-feed/backend/internal/platform/database/fx"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
	"github.com/larb26656/my-feed/backend/internal/platform/http/middleware"
	"github.com/larb26656/my-feed/backend/internal/platform/outbound"
)

// ProductionOptions builds the production Fx graph: module providers plus explicit
// HTTP/MCP/worker activations. Constructors do not listen or start workers; those
// run only through the activations and lifecycle hooks included here.
func ProductionOptions(cfg Config) []fx.Option {
	client := outbound.NewClient(http.DefaultClient)
	return []fx.Option{
		fx.Supply(cfg),
		fx.Supply(databasefx.Path(cfg.DatabasePath)),
		fx.Supply(filefx.UploadsDir(cfg.UploadsDir)),
		fx.Supply(fetchfx.Config{
			RetryBackoff:     cfg.Fetch.RetryBackoff,
			ScheduleInterval: cfg.Fetch.ScheduleInterval,
			ExecutorPoll:     cfg.Fetch.ExecutorPoll,
			AttemptTimeout:   cfg.Fetch.AttemptTimeout,
			Concurrency:      cfg.Fetch.Concurrency,
		}),
		fx.Supply(authsvc.Config{
			Username:   cfg.Auth.Username,
			Password:   cfg.Auth.Password,
			JWTSecret:  cfg.Auth.JWTSecret,
			AccessTTL:  cfg.Auth.AccessTTL,
			RefreshTTL: cfg.Auth.RefreshTTL,
		}),
		fx.Provide(func() []typeapi.Definition {
			return []typeapi.Definition{
				sourcerss.Definition(client),
				sourceyoutube.Definition(client),
				sourcedevto.Definition(client),
				sourcemedium.Definition(client),
				sourcebluesky.Definition(client),
				sourcepush.Definition(),
			}
		}),

		databasefx.Module,
		httpfx.Module,
		fx.Provide(provideProductionAPIGroups),

		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		entryfx.Module,
		fetchfx.Module,
		sourcelifecyclefx.Module,
		authfx.Module,

		sourcefx.EnsureSavedLinks,
		authfx.HTTP,
		sourcetypefx.HTTP,
		sourcefx.HTTP,
		entryfx.HTTP,
		fetchfx.HTTP,
		entryfx.MCP,
		sourcefx.MCP,
		fetchfx.Workers,

		fx.Invoke(configurePlatformRoutes),
		fx.Invoke(mountMCP),
	}
}

func provideProductionAPIGroups(r *gin.Engine, cfg Config) (httpfx.APIRoutes, httpfx.PublicAPI) {
	api := r.Group("/api/v1")
	protected := api.Group("")
	protected.Use(middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey))
	return httpfx.APIRoutes{RouterGroup: protected}, httpfx.PublicAPI{RouterGroup: api}
}

func configurePlatformRoutes(r *gin.Engine, cfg Config) {
	configureJSONValidator.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			v.RegisterTagNameFunc(func(field reflect.StructField) string {
				name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return ""
				}
				return name
			})
		}
	})
	httpx.ServeWeb(r, cfg.WebRoot)
	apidocs.Register(r)
	r.GET("/healthz", health)
}

func mountMCP(r *gin.Engine, server *mcp.Server, cfg Config) {
	r.Any("/mcp", middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey), gin.WrapH(entrymcp.NewStreamableHandler(server)))
}
