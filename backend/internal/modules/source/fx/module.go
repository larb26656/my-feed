// Package fx declares Source composition providers and HTTP/MCP activation for Uber Fx.
//
// Domain, service, repository, and adapter packages stay Fx-free; only this
// composition package imports go.uber.org/fx.
package fx

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/fx"

	sourcehttp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/http"
	sourcemcp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/mcp"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/source/repository"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
)

// CoreTag names Source-owned ports consumed by sourcelifecycle (not the public
// Lifecycle/Remover/Preview bindings peers resolve).
const CoreTag = `name:"sourceCore"`

// Module provides Source persistence and Reader/EntryReader bindings without
// mounting HTTP, registering MCP tools, or seeding Saved Links. Concrete
// *sourcesvc.Service stays private; peers resolve sourceapi.EntryReader (and
// Reader) instead.
//
// Preparer, Obtainer, and Storage come from sourcetype and file modules.
// DeletionSourceReader stays a distinct CoreTag binding so sourcelifecycle
// Preview can take a tagged port without exporting *sourcesvc.Service or
// retagging the public Reader.
var Module = fx.Module("source",
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		sourcesvc.New,
		fx.Private,
	),
	fx.Provide(
		fx.Annotate(bindEntryReader, fx.As(new(sourceapi.EntryReader))),
		fx.Annotate(bindReader, fx.As(new(sourceapi.Reader))),
		fx.Annotate(bindCoreLifecycle, fx.As(new(sourceapi.Lifecycle)), fx.ResultTags(CoreTag)),
		fx.Annotate(bindCoreDeletion, fx.As(new(sourceapi.Deletion)), fx.ResultTags(CoreTag)),
		fx.Annotate(bindDeletionSourceReader, fx.As(new(sourceapi.DeletionSourceReader)), fx.ResultTags(CoreTag)),
		sourcehttp.NewHandler,
		provideMCPRegistrar,
		provideSavedLinksSeeder,
	),
)

// EnsureSavedLinks seeds the system manual Source at start. Include explicitly;
// registering Module alone does not seed. Production and fixtures that need
// Saved Links (save-link, list Sources on empty DB) opt in.
var EnsureSavedLinks = fx.Module("source.ensure_saved_links",
	fx.Invoke(runSavedLinksSeeder),
)

// HTTP mounts Source routes on the shared API group. Include explicitly;
// registering Module alone does not activate HTTP. Requires sourcelifecycle
// Lifecycle/Remover/Preview providers in the graph.
var HTTP = fx.Module("source.http",
	fx.Invoke(registerHTTP),
)

// MCP registers Source-owned tools on the shared MCP server. Include explicitly.
var MCP = fx.Module("source.mcp",
	fx.Invoke(registerMCP),
)

// MCPRegistrar captures private Source service for tool registration.
type MCPRegistrar struct {
	register func(*mcp.Server)
}

// SavedLinksSeeder captures private Source service for optional startup seeding.
type SavedLinksSeeder struct {
	ensure func(context.Context) error
}

func provideRepository(pool *database.Pool) *sourcesqlite.Repository {
	return sourcesqlite.NewRepository(pool)
}

func bindEntryReader(s *sourcesvc.Service) sourceapi.EntryReader { return s }
func bindReader(s *sourcesvc.Service) sourceapi.Reader           { return s }
func bindCoreLifecycle(s *sourcesvc.Service) sourceapi.Lifecycle { return s }
func bindCoreDeletion(s *sourcesvc.Service) sourceapi.Deletion   { return s }
func bindDeletionSourceReader(s *sourcesvc.Service) sourceapi.DeletionSourceReader {
	return s
}

func provideMCPRegistrar(s *sourcesvc.Service) MCPRegistrar {
	return MCPRegistrar{register: func(server *mcp.Server) {
		sourcemcp.RegisterTools(server, s)
	}}
}

func provideSavedLinksSeeder(s *sourcesvc.Service) SavedLinksSeeder {
	return SavedLinksSeeder{ensure: func(ctx context.Context) error {
		_, err := s.EnsureSavedLinks(ctx)
		return err
	}}
}

func runSavedLinksSeeder(s SavedLinksSeeder) error {
	return s.ensure(context.Background())
}

func registerHTTP(h *sourcehttp.Handler, api httpfx.APIRoutes) {
	h.RegisterRoutes(api.Group("/sources"))
}

func registerMCP(reg MCPRegistrar, server *mcp.Server) {
	reg.register(server)
}
