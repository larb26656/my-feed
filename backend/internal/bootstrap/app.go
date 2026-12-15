package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	authhttp "github.com/larb26656/my-feed/backend/internal/modules/auth/adapter/http"
	authsqlite "github.com/larb26656/my-feed/backend/internal/modules/auth/adapter/sqlite"
	authsvc "github.com/larb26656/my-feed/backend/internal/modules/auth/service"
	entryhttp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/http"
	entrymcp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/mcp"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/pagemeta"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	fetchhttp "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/http"
	"github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/runtime"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	fetchsvc "github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	filehttp "github.com/larb26656/my-feed/backend/internal/modules/file/adapter/http"
	filestorage "github.com/larb26656/my-feed/backend/internal/modules/file/service"
	sourcehttp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/http"
	sourcemcp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/mcp"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	storyhttp "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/http"
	storysqlite "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/sqlite"
	storysvc "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	sourcebluesky "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/bluesky"
	sourcedevto "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/devto"
	typehttp "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/http"
	sourcemedium "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/medium"
	sourcepush "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	sourcerss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	sourceyoutube "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/youtube"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apidocs"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/platform/http/middleware"
	"github.com/larb26656/my-feed/backend/internal/platform/outbound"
)

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

type App struct {
	Pool          *database.Pool
	Router        *gin.Engine
	fetchLoops    *runtime.Loops
	stopFetchOnce sync.Once
}

var configureJSONValidator sync.Once

func New(ctx context.Context) (*App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	return NewWithConfig(ctx, cfg)
}

func NewWithConfig(ctx context.Context, cfg Config) (*App, error) {
	pool, err := database.NewPool(ctx, cfg.DatabasePath)
	if err != nil {
		return nil, err
	}

	sourceRepo := sourcesqlite.NewRepository(pool)
	sourceService := sourcesvc.New(sourceRepo, pool)
	files := filestorage.New(cfg.UploadsDir)
	sourceService.SetFileStorage(files)

	client := outbound.NewClient(http.DefaultClient)
	typeRegistry, err := typesvc.New(sourcerss.Definition(client), sourceyoutube.Definition(client), sourcedevto.Definition(client), sourcemedium.Definition(client), sourcebluesky.Definition(client), sourcepush.Definition())
	if err != nil {
		return nil, errors.Join(fmt.Errorf("register source types: %w", err), pool.Close())
	}
	sourceService.SetSourceTypes(typeRegistry)

	// init default source
	if _, err := sourceService.EnsureSavedLinks(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ensure saved links source: %w", err), pool.Close())
	}

	entryRepo := entrysqlite.NewRepository(pool)
	entryService := entrysvc.New(entryRepo, sourceService, pool)
	entryService.SetPageMetadata(pagemeta.New(outbound.NewClient(&http.Client{Timeout: 15 * time.Second})))

	obtainRegistry := typeRegistry
	sourceService.SetObtainer(obtainRegistry)

	fetchRepo := fetchsqlite.NewRepository(pool)
	fetchService := fetchsvc.New(
		fetchRepo,
		sourceService,
		obtainRegistry,
		entrysvc.NewIngester(entryService),
		realClock{},
		cfg.Fetch.RetryBackoff,
		cfg.Fetch.ScheduleInterval,
	)

	fetchLoops := runtime.NewLoops(fetchService, cfg.Fetch.ExecutorPoll, cfg.Fetch.AttemptTimeout, cfg.Fetch.Concurrency)
	if err := fetchLoops.Start(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("recover fetch jobs: %w", err), pool.Close())
	}

	configureJSONValidator.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			v.RegisterTagNameFunc(func(field reflect.StructField) string {
				name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return ""
				}
				return name
			})
		}
	})

	authService := authsvc.New(authsqlite.NewRepository(pool), pool, authsvc.Config{
		Username:   cfg.Auth.Username,
		Password:   cfg.Auth.Password,
		JWTSecret:  cfg.Auth.JWTSecret,
		AccessTTL:  cfg.Auth.AccessTTL,
		RefreshTTL: cfg.Auth.RefreshTTL,
	})

	r := httpx.NewRouter()
	filehttp.RegisterRoutes(r.Group("/media"), cfg.UploadsDir)
	httpx.ServeWeb(r, cfg.WebRoot)
	apidocs.Register(r)

	r.GET("/healthz", health)

	api := r.Group("/api/v1")
	authhttp.NewHandler(authService).RegisterRoutes(api.Group("/auth"))

	protected := api.Group("")
	protected.Use(middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey))

	sourceLifecycle := sourcelifecycle.New(pool, sourceService, fetchService)
	sourceHandler := sourcehttp.NewHandler(
		sourceService,
		sourceLifecycle,
		sourcelifecycle.NewDeletion(pool, sourceService, entryService, fetchService),
		sourcelifecycle.NewPreview(sourceService, entryService),
	)
	sourceHandler.RegisterRoutes(protected.Group("/sources"))
	typehttp.RegisterRoutes(protected, typeRegistry)
	entryHandler := entryhttp.NewHandler(entryService)
	entryHandler.RegisterRoutes(protected.Group("/entries"))
	entryHandler.RegisterFeedRoutes(protected)
	storyhttp.NewHandler(storysvc.New(entryService, sourceService, storysqlite.NewRepository(pool))).RegisterRoutes(protected)
	fetchhttp.NewHandler(fetchService).RegisterRoutes(protected.Group("/fetch-jobs"))

	mcpServer := entrymcp.NewServer()
	sourcemcp.RegisterTools(mcpServer, sourceService)
	entrymcp.RegisterTools(mcpServer, entryService)
	r.Any("/mcp", middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey), gin.WrapH(entrymcp.NewStreamableHandler(mcpServer)))

	return &App{Pool: pool, Router: r, fetchLoops: fetchLoops}, nil
}

func (a *App) Close() {
	if a.fetchLoops != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		a.stopFetch(ctx)
	}
	if a.Pool != nil {
		if err := a.Pool.Close(); err != nil {
			slog.Error("close database pool", "error", err)
		}
	}
}

func (a *App) stopFetch(ctx context.Context) {
	a.stopFetchOnce.Do(func() { a.fetchLoops.Stop(ctx) })
}

func Run(ctx context.Context) error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	app, err := NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.Close()

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: app.Router}
	errCh := make(chan error, 1)
	go func() {
		fmt.Println("listening on", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		workersDone := make(chan struct{})
		go func() { app.stopFetch(shutdownCtx); close(workersDone) }()
		_ = srv.Shutdown(shutdownCtx)
		<-workersDone
		err := <-errCh
		if err == nil || err == http.ErrServerClosed {
			return nil
		}
		return err
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// @Summary Health check
// @Tags Health
// @Produce json
// @Success 200 {object} healthResponse
// @Router /healthz [get]
func health(c *gin.Context) { c.JSON(http.StatusOK, healthResponse{Status: "ok"}) }

type healthResponse struct {
	Status string `json:"status"`
}
