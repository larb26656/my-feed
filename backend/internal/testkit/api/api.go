// Package api wires Entry and Source HTTP tests without starting fetch workers.
package api

import (
	"context"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	entryhttp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/http"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	fetchhttp "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/http"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	fetchsvc "github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	filestorage "github.com/larb26656/my-feed/backend/internal/modules/file/service"
	sourcehttp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/http"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

// New mounts the production module routes and services on Gin. Bootstrap tests
// separately cover fetch hooks and worker wiring.
func New(t testing.TB) *gin.Engine {
	t.Helper()
	return NewWithUploads(t, t.TempDir())
}

func NewWithUploads(t testing.TB, uploads string) *gin.Engine {
	t.Helper()
	return NewWithPool(t, uploads, testkit.NewDatabase(t))
}

func NewWithPool(t testing.TB, uploads string, pool *database.Pool) *gin.Engine {
	t.Helper()
	sourceRepo := sourcesqlite.NewRepository(pool.DB)
	sources := sourcesvc.New(sourceRepo)
	sources.SetFileStorage(filestorage.New(uploads))
	_, err := sources.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	entries := entrysvc.New(entrysqlite.NewRepository(pool.DB), sources)
	router := httpx.NewRouter()
	fetch := fetchsvc.New(fetchsqlite.NewRepository(pool.DB), sources, nil, nil, nil, time.Minute, time.Minute)
	sourceHandler := sourcehttp.NewHandler(sources, sourcelifecycle.New(pool, sources, fetch))
	sourceHandler.SetDeletion(sourcelifecycle.NewDeletion(pool, sources, entries, fetch))
	sourceHandler.SetDeletionPreview(sourcelifecycle.NewPreview(sources, entries))
	sourceHandler.RegisterRoutes(router.Group("/api/v1/sources"))
	entryhttp.NewHandler(entries).RegisterRoutes(router.Group("/api/v1/entries"))
	fetchhttp.NewHandler(fetch).RegisterRoutes(router.Group("/api/v1/fetch-jobs"))
	return router
}
