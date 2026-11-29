package bootstrap_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/larb26656/my-feed/backend/internal/bootstrap"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/larb26656/my-feed/backend/internal/testkit"
)

func TestProductionAppStartsAndStopsViaFxLifecycle(t *testing.T) {
	// Arrange — NewWithConfig starts the Fx graph (pool, workers). TCP listen
	// stays in bootstrap.Run; this test uses httptest against Router only.
	dbPath := filepath.Join(t.TempDir(), "lifecycle.db")
	seed, err := database.NewPool(context.Background(), dbPath)
	require.NoError(t, err)
	testkit.Migrate(t, seed.DB)
	require.NoError(t, seed.Close())

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	app, err := bootstrap.NewWithConfig(ctx, bootstrap.Config{
		DatabasePath: dbPath,
		UploadsDir:   t.TempDir(),
		HTTPAddr:     ":0",
		Auth: bootstrap.AuthConfig{
			Username:   "admin",
			Password:   "secret",
			JWTSecret:  "lifecycle-secret",
			AccessTTL:  time.Minute,
			RefreshTTL: time.Hour,
		},
		Fetch: bootstrap.FetchConfig{
			RetryBackoff:     time.Hour,
			ScheduleInterval: time.Hour,
			ExecutorPoll:     time.Hour,
			AttemptTimeout:   time.Minute,
			Concurrency:      1,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, app.Router)
	require.NotNil(t, app.Pool)

	// Act
	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	app.Close() // Fx OnStop: fetch workers + pool (no manual dual-stop)

	// Assert
	require.Equal(t, http.StatusOK, w.Code)
}
