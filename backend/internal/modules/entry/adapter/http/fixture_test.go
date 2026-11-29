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

// newApp composes Entry HTTP with Source providers and Saved Links seed.
// Auth middleware, Fetch Module, and Source HTTP stay off unless opts add them.
func newApp(t testing.TB, opts ...fx.Option) *fxtest.App {
	t.Helper()
	return fxtest.NewApp(t, append([]fx.Option{
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		entryfx.HTTP,
	}, opts...)...)
}

// withSourceHTTP opts into Source HTTP plus the Fetch providers sourcelifecycle
// needs. Fetch workers stay off.
func withSourceHTTP() fx.Option {
	return fx.Options(
		fxtest.FetchConfig(),
		fetchfx.Module,
		sourcelifecyclefx.Module,
		sourcefx.HTTP,
	)
}

// newRouter is the Entry handler convenience that also mounts Source HTTP for
// Arrange (create/list Sources). Scenarios that only need Entry routes should
// call newApp directly.
func newRouter(t testing.TB, opts ...fx.Option) *gin.Engine {
	t.Helper()
	return newApp(t, append([]fx.Option{fxtest.HarnessDefinitions(), withSourceHTTP()}, opts...)...).Engine()
}
