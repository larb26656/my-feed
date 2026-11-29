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
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

// newApp mounts Fetch Job + Source HTTP (create Sources for Arrange). Workers off.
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
		sourcefx.HTTP,
		fetchfx.HTTP,
	}, opts...)...)
}

func newRouter(t testing.TB, opts ...fx.Option) *gin.Engine {
	t.Helper()
	return newApp(t, append([]fx.Option{fxtest.HarnessDefinitions()}, opts...)...).Engine()
}
