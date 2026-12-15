// Package api wires Entry and Source HTTP tests without starting fetch workers.
package api

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	sourceyoutube "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/youtube"

	"github.com/gin-gonic/gin"
	entryhttp "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/http"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/pagemeta"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	entrysvc "github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	fetchhttp "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/http"
	fetchsqlite "github.com/larb26656/my-feed/backend/internal/modules/fetch/adapter/sqlite"
	fetchsvc "github.com/larb26656/my-feed/backend/internal/modules/fetch/service"
	filehttp "github.com/larb26656/my-feed/backend/internal/modules/file/adapter/http"
	filestorage "github.com/larb26656/my-feed/backend/internal/modules/file/service"
	sourcehttp "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/http"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	storyhttp "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/http"
	storysqlite "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/adapter/sqlite"
	storysvc "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	typehttp "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/http"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/platform/outbound"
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
	return NewWithDefinitions(t, uploads)
}

// NewWithDB mounts production routes and returns the database they use so a
// test can place explicit timestamps before listing Entries.
func NewWithDB(t testing.TB) (*gin.Engine, *sql.DB) {
	t.Helper()
	return newEngine(t, t.TempDir())
}

func NewWithDefinitions(t testing.TB, uploads string, extra ...typeapi.Definition) *gin.Engine {
	t.Helper()
	engine, _ := newEngine(t, uploads, extra...)
	return engine
}

func NewWithPool(t testing.TB, uploads string, pool *database.Pool) *gin.Engine {
	t.Helper()
	engine, _ := newEngineWithPool(t, uploads, pool, nil)
	return engine
}

// NewWithPageMetadata mounts production routes with a bookmark metadata reader.
func NewWithPageMetadata(t testing.TB, reader entrysvc.PageMetadataReader) *gin.Engine {
	t.Helper()
	engine, _ := newEngineWithPool(t, t.TempDir(), testkit.NewDatabase(t), reader)
	return engine
}

func newEngine(t testing.TB, uploads string, extra ...typeapi.Definition) (*gin.Engine, *sql.DB) {
	t.Helper()
	return newEngineWithPool(t, uploads, testkit.NewDatabase(t), nil, extra...)
}

func newEngineWithPool(t testing.TB, uploads string, pool *database.Pool, reader entrysvc.PageMetadataReader, extra ...typeapi.Definition) (*gin.Engine, *sql.DB) {
	t.Helper()
	sourceRepo := sourcesqlite.NewRepository(pool)
	sources := sourcesvc.New(sourceRepo, pool)
	sources.SetFileStorage(filestorage.New(uploads))
	_, err := sources.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	entries := entrysvc.New(entrysqlite.NewRepository(pool), sources, pool)
	if reader == nil {
		reader = pagemeta.New(outbound.NewClient(&http.Client{Timeout: 15 * time.Second}))
	}
	entries.SetPageMetadata(reader)
	router := httpx.NewRouter()
	filehttp.RegisterRoutes(router.Group("/media"), uploads)
	fetch := fetchsvc.New(fetchsqlite.NewRepository(pool), sources, nil, nil, nil, time.Minute, time.Minute)
	sourceHandler := sourcehttp.NewHandler(
		sources,
		sourcelifecycle.New(pool, sources, fetch),
		sourcelifecycle.NewDeletion(pool, sources, entries, fetch),
		sourcelifecycle.NewPreview(sources, entries),
	)
	sourceHandler.RegisterRoutes(router.Group("/api/v1/sources"))
	typeRegistry, err := typesvc.New(append([]typeapi.Definition{rss.Definition(http.DefaultClient), sourceyoutube.Definition(http.DefaultClient), push.Definition()}, extra...)...)
	require.NoError(t, err)
	sources.SetSourceTypes(typeRegistry)
	sources.SetObtainer(typeRegistry)
	typehttp.RegisterRoutes(router.Group("/api/v1"), typeRegistry)
	entryHandler := entryhttp.NewHandler(entries)
	entryHandler.RegisterRoutes(router.Group("/api/v1/entries"))
	entryHandler.RegisterFeedRoutes(router.Group("/api/v1"))
	storyhttp.NewHandler(storysvc.New(entries, sources, storysqlite.NewRepository(pool))).RegisterRoutes(router.Group("/api/v1"))
	fetchhttp.NewHandler(fetch).RegisterRoutes(router.Group("/api/v1/fetch-jobs"))
	return router, pool.DB
}
