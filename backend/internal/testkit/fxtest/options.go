package fxtest

import (
	"net/http"
	"time"

	"go.uber.org/fx"

	fetchfx "github.com/larb26656/my-feed/backend/internal/modules/fetch/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	sourceyoutube "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/youtube"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
)

// HarnessDefinitions replaces the platform empty catalog with the module-fixture
// defaults (RSS, YouTube, Push) plus any extras — matching the former testkit/api set.
func HarnessDefinitions(extra ...typeapi.Definition) fx.Option {
	defs := append([]typeapi.Definition{
		rss.Definition(http.DefaultClient),
		sourceyoutube.Definition(http.DefaultClient),
		push.Definition(),
	}, extra...)
	return fx.Replace(defs)
}

// UploadsDir replaces the harness temp uploads directory (profile-image scenarios).
func UploadsDir(dir string) fx.Option {
	return fx.Replace(filefx.UploadsDir(dir))
}

// FetchConfig supplies lean Fetch timings for module fixtures (workers stay off
// unless fetchfx.Workers is included separately).
func FetchConfig() fx.Option {
	return fx.Supply(fetchfx.Config{
		RetryBackoff:     time.Minute,
		ScheduleInterval: time.Minute,
		ExecutorPoll:     time.Minute,
		AttemptTimeout:   time.Minute,
		Concurrency:      1,
	})
}
