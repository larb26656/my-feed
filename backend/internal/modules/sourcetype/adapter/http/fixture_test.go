package http_test

import (
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

// newRouter mounts only SourceType HTTP — catalog discovery does not need Source/Entry/Fetch.
func newRouter(t testing.TB, opts ...fx.Option) *gin.Engine {
	t.Helper()
	return fxtest.NewApp(t, append([]fx.Option{
		sourcetypefx.Module,
		sourcetypefx.HTTP,
	}, opts...)...).Engine()
}

func newRouterWithDefinitions(t testing.TB, extra ...typeapi.Definition) *gin.Engine {
	t.Helper()
	return newRouter(t, fxtest.HarnessDefinitions(extra...))
}
