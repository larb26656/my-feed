// Package source provides canonical Source fixtures for Persistence and HTTP tests.
package source

import (
	"context"
	"testing"

	"github.com/google/uuid"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	"github.com/stretchr/testify/require"
)

// Fixture creates Sources the owning module’s way (domain + sqlite adapter).
type Fixture struct {
	t    testing.TB
	repo *sourcesqlite.Repository
}

// New returns a canonical Source fixture bound to pool.
func New(t testing.TB, pool *database.Pool) *Fixture {
	t.Helper()
	return &Fixture{t: t, repo: sourcesqlite.NewRepository(pool)}
}

// RSS persists an active RSS Source.
func (f *Fixture) RSS(name, feedURL string) *domain.Source {
	f.t.Helper()
	src, err := domain.NewRSSSource(name, feedURL)
	require.NoError(f.t, err)
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	return src
}

// Push persists an active Push Source with a stable key.
func (f *Fixture) Push(name string) *domain.Source {
	f.t.Helper()
	src, err := domain.NewFetchableSource(name, domain.TypePush, map[string]any{}, uuid.NewString())
	require.NoError(f.t, err)
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	return src
}
