// Package fx declares Fetch composition providers, HTTP activation, and worker lifecycle.
package fx

import (
	"context"
	"time"

	"go.uber.org/fx"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	fetchhttp "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/http"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/runtime"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	fetchapi "github.com/larb26656/my-feed/backend/internal/modules/fetch/api"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/repository"
	fetchsvc "github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpfx "github.com/larb26656/my-feed/backend/internal/platform/http/fx"
)

// Config holds Fetch Job service and worker timings supplied by the composition root.
type Config struct {
	RetryBackoff     time.Duration
	ScheduleInterval time.Duration
	ExecutorPoll     time.Duration
	AttemptTimeout   time.Duration
	Concurrency      int
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// Module provides Fetch persistence and API bindings without mounting HTTP or
// starting workers. Concrete *fetchsvc.Service stays private. *runtime.Loops is
// constructed only when Workers (or another consumer) requires it.
var Module = fx.Module("fetch",
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		provideService,
		fx.Private,
	),
	fx.Provide(
		fetchhttp.NewHandler,
		provideLoops,
		fx.Annotate(bindSourceLifecycle, fx.As(new(fetchapi.SourceLifecycle))),
		fx.Annotate(bindDeletion, fx.As(new(fetchapi.Deletion))),
		func() fetchsvc.Clock { return realClock{} },
	),
)

// HTTP mounts Fetch Job routes on the shared API group. Include explicitly.
var HTTP = fx.Module("fetch.http",
	fx.Invoke(registerHTTP),
)

// Workers starts fetch scheduler/executor loops via Fx lifecycle. Include
// explicitly; registering Module alone does not start workers.
var Workers = fx.Module("fetch.workers",
	fx.Invoke(registerWorkerLifecycle),
)

func provideRepository(pool *database.Pool) *fetchsqlite.Repository {
	return fetchsqlite.NewRepository(pool)
}

func provideService(
	repo repository.Repository,
	sources sourceapi.Reader,
	obtain typeapi.Obtainer,
	ingest entryapi.Ingester,
	clock fetchsvc.Clock,
	cfg Config,
) *fetchsvc.Service {
	return fetchsvc.New(repo, sources, obtain, ingest, clock, cfg.RetryBackoff, cfg.ScheduleInterval)
}

func bindSourceLifecycle(s *fetchsvc.Service) fetchapi.SourceLifecycle { return s }
func bindDeletion(s *fetchsvc.Service) fetchapi.Deletion               { return s }

func provideLoops(svc *fetchsvc.Service, cfg Config) *runtime.Loops {
	return runtime.NewLoops(svc, cfg.ExecutorPoll, cfg.AttemptTimeout, cfg.Concurrency)
}

func registerHTTP(h *fetchhttp.Handler, api httpfx.APIRoutes) {
	h.RegisterRoutes(api.Group("/fetch-jobs"))
}

func registerWorkerLifecycle(lc fx.Lifecycle, loops *runtime.Loops) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error { return loops.Start(ctx) },
		OnStop: func(ctx context.Context) error {
			loops.Stop(ctx)
			return nil
		},
	})
}
