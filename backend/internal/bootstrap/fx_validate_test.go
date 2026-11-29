package bootstrap_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/larb26656/my-feed/backend/internal/bootstrap"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
)

func TestProductionGraphValidates(t *testing.T) {
	err := fx.ValidateApp(append(bootstrap.ProductionOptions(testProductionConfig()), fx.NopLogger)...)
	require.NoError(t, err)
}

func TestProductionGraphUsesOrchestratorLifecycleNotConcreteSourceService(t *testing.T) {
	require.NoError(t, fx.ValidateApp(append(bootstrap.ProductionOptions(testProductionConfig()),
		fx.NopLogger,
		fx.Invoke(func(sourceapi.Lifecycle) {}),
	)...))

	err := fx.ValidateApp(append(bootstrap.ProductionOptions(testProductionConfig()),
		fx.NopLogger,
		fx.Invoke(func(*sourcesvc.Service) {}),
	)...)
	require.Error(t, err)
}

func testProductionConfig() bootstrap.Config {
	return bootstrap.Config{
		DatabasePath: "data/validate.db",
		UploadsDir:   "data/uploads",
		HTTPAddr:     ":8080",
		Auth: bootstrap.AuthConfig{
			Username:   "admin",
			Password:   "secret",
			JWTSecret:  "validate-secret",
			AccessTTL:  time.Minute,
			RefreshTTL: time.Hour,
		},
		Fetch: bootstrap.FetchConfig{
			RetryBackoff:     time.Minute,
			ScheduleInterval: time.Minute,
			ExecutorPoll:     time.Second,
			AttemptTimeout:   time.Minute,
			Concurrency:      2,
		},
	}
}
