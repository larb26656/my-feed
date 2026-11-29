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

// newApp composes Entry + Source HTTP for module fixtures: temp DB, open API
// groups. Auth middleware and fetch workers stay off. Pass
// fxtest.HarnessDefinitions once when replacing the empty platform catalog.
func newApp(t testing.TB, opts ...fx.Option) *fxtest.App {
	t.Helper()
	return fxtest.NewApp(t, append([]fx.Option{
		fxtest.FetchConfig(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		entryfx.Module,
		fetchfx.Module,
		sourcelifecyclefx.Module,
		sourcefx.HTTP,
		entryfx.HTTP,
	}, opts...)...)
}

func newRouter(t testing.TB, opts ...fx.Option) *gin.Engine {
	t.Helper()
	return newApp(t, append([]fx.Option{fxtest.HarnessDefinitions()}, opts...)...).Engine()
}
