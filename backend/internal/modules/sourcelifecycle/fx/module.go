// Package fx declares sourcelifecycle as the sole Fx provider of Source
// Lifecycle, SourceRemover, and SourceDeletionPreview bindings.
package fx

import (
	"go.uber.org/fx"

	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
)

// Must match source/fx.CoreTag — Source-owned ports wrapped by this orchestrator.
const sourceCoreTag = `name:"sourceCore"`

// Module is the sole provider of HTTP-facing Source lifecycle/removal/preview APIs.
// Requires Source core-tagged ports and Fetch SourceLifecycle/Deletion in the graph.
var Module = fx.Module("sourcelifecycle",
	fx.Provide(
		fx.Annotate(
			sourcelifecycle.New,
			fx.ParamTags(``, sourceCoreTag, ``),
			fx.As(new(sourceapi.Lifecycle)),
		),
		fx.Annotate(
			sourcelifecycle.NewDeletion,
			fx.ParamTags(``, sourceCoreTag, ``, ``),
			fx.As(new(sourceapi.SourceRemover)),
		),
		fx.Annotate(
			sourcelifecycle.NewPreview,
			fx.ParamTags(sourceCoreTag, ``),
			fx.As(new(sourceapi.SourceDeletionPreview)),
		),
	),
)
