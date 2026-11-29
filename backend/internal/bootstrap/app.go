package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

type App struct {
	Pool   *database.Pool
	Router *gin.Engine
	fxApp  *fx.App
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
	var pool *database.Pool
	var router *gin.Engine

	fxApp := fx.New(append(
		ProductionOptions(cfg),
		fx.NopLogger,
		fx.Populate(&pool, &router),
	)...)
	if err := fxApp.Err(); err != nil {
		return nil, err
	}
	if err := fxApp.Start(ctx); err != nil {
		return nil, err
	}
	return &App{Pool: pool, Router: router, fxApp: fxApp}, nil
}

// Close stops the Fx app: fetch workers (when Workers was activated) and the
// database pool via lifecycle OnStop hooks.
func (a *App) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := a.fxApp.Stop(ctx); err != nil {
		slog.Error("stop application", "error", err)
	}
}

// Run listens on cfg.HTTPAddr. TCP listen/serve stays here (not on Fx lifecycle)
// so cmd/api and bootstrap tests keep httptest-friendly NewWithConfig without a
// bound port. Pool close and fetch worker stop run only through Fx via Close.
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
		_ = srv.Shutdown(shutdownCtx)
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
