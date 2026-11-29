// Package fx declares Entry composition providers and HTTP/MCP activation for Uber Fx.
//
// Domain, service, repository, and adapter packages stay Fx-free; only this
// composition package imports go.uber.org/fx.
package fx

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/fx"

	entryhttp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/http"
	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
)

// Module provides Entry persistence, API bindings, and the HTTP handler without
// mounting routes. Concrete *entrysvc.Service stays private.
var Module = fx.Module("entry",
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		entrysvc.New,
		fx.Private,
	),
	fx.Provide(
		entryhttp.NewHandler,
		fx.Annotate(entrysvc.NewIngester, fx.As(new(entryapi.Ingester))),
		fx.Annotate(bindDeletion, fx.As(new(entryapi.Deletion))),
		fx.Annotate(bindDeletionPreview, fx.As(new(entryapi.DeletionPreview))),
		entrymcp.NewServer,
		provideMCPRegistrar,
	),
)

// HTTP mounts Entry and Feed routes on the shared API group. Include this
// option explicitly; registering Module alone does not activate HTTP.
var HTTP = fx.Module("entry.http",
	fx.Invoke(registerHTTP),
)

// MCP registers Entry-owned tools on the shared MCP server. Include explicitly.
var MCP = fx.Module("entry.mcp",
	fx.Invoke(registerMCP),
)

// MCPRegistrar captures private Entry service for tool registration.
type MCPRegistrar struct {
	register func(*mcp.Server)
}

func provideRepository(pool *database.Pool) *entrysqlite.Repository {
	return entrysqlite.NewRepository(pool)
}

func bindDeletion(s *entrysvc.Service) entryapi.Deletion               { return s }
func bindDeletionPreview(s *entrysvc.Service) entryapi.DeletionPreview { return s }

func provideMCPRegistrar(s *entrysvc.Service) MCPRegistrar {
	return MCPRegistrar{register: func(server *mcp.Server) {
		entrymcp.RegisterTools(server, s)
	}}
}

func registerHTTP(h *entryhttp.Handler, api httpfx.APIRoutes) {
	h.RegisterRoutes(api.Group("/entries"))
	h.RegisterFeedRoutes(api.RouterGroup)
}

func registerMCP(reg MCPRegistrar, server *mcp.Server) {
	reg.register(server)
}
