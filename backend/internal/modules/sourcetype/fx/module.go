// Package fx declares Source Type composition providers and HTTP activation.
package fx

import (
	"go.uber.org/fx"

	typehttp "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/http"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
)

// Module provides the type registry as Catalog/Preparer/Obtainer.
// Concrete *typesvc.Registry stays private; peers resolve the api interfaces.
// The composition root must Provide []typeapi.Definition.
var Module = fx.Module("sourcetype",
	fx.Provide(
		provideRegistry,
		fx.Private,
	),
	fx.Provide(
		fx.Annotate(bindCatalog, fx.As(new(typeapi.Catalog))),
		fx.Annotate(bindPreparer, fx.As(new(typeapi.Preparer))),
		fx.Annotate(bindObtainer, fx.As(new(typeapi.Obtainer))),
	),
)

// HTTP mounts GET /source-types on the shared API group. Include explicitly.
var HTTP = fx.Module("sourcetype.http",
	fx.Invoke(registerHTTP),
)

func provideRegistry(defs []typeapi.Definition) (*typesvc.Registry, error) {
	return typesvc.New(defs...)
}

func bindCatalog(r *typesvc.Registry) typeapi.Catalog   { return r }
func bindPreparer(r *typesvc.Registry) typeapi.Preparer { return r }
func bindObtainer(r *typesvc.Registry) typeapi.Obtainer { return r }

func registerHTTP(api httpfx.APIRoutes, catalog typeapi.Catalog) {
	typehttp.RegisterRoutes(api.RouterGroup, catalog)
}
