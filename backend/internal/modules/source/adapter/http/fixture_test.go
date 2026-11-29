package http_test

import (
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	fetchfx "github.com/larb26656/my-feed/backend/internal/modules/fetch/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcelifecyclefx "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/fx"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

// newApp composes Source HTTP with Entry/Fetch/SourceType routes needed by
// deletion-preview and catalog scenarios. Auth and fetch workers stay off.
// Callers supply type definitions once via fxtest.HarnessDefinitions (do not
// stack multiple Replaces for []Definition).
func newApp(t testing.TB, opts ...fx.Option) *fxtest.App {
	t.Helper()
	return fxtest.NewApp(t, append([]fx.Option{
		fxtest.FetchConfig(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		fetchfx.Module,
		sourcelifecyclefx.Module,
		sourcetypefx.HTTP,
		sourcefx.HTTP,
		entryfx.HTTP,
		fetchfx.HTTP,
	}, opts...)...)
}

func newRouter(t testing.TB, opts ...fx.Option) *gin.Engine {
	t.Helper()
	return newApp(t, append([]fx.Option{fxtest.HarnessDefinitions()}, opts...)...).Engine()
}

func newRouterWithDefinitions(t testing.TB, extra ...typeapi.Definition) *gin.Engine {
	t.Helper()
	return newApp(t, fxtest.HarnessDefinitions(extra...)).Engine()
}

func newRouterWithUploads(t testing.TB, dir string) *gin.Engine {
	t.Helper()
	return newRouter(t, fxtest.UploadsDir(dir))
}
