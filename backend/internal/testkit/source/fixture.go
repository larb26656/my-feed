// Package source provides canonical Source fixtures for Persistence, HTTP, and MCP tests.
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

// Repo exposes the sqlite Source repository for assertions and Act calls in Persistence tests.
func (f *Fixture) Repo() *sourcesqlite.Repository {
	return f.repo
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

// ManualSavedLinks persists the system manual Source (Saved links).
func (f *Fixture) ManualSavedLinks() *domain.Source {
	f.t.Helper()
	src, err := domain.NewManualSource(domain.SavedLinksName)
	require.NoError(f.t, err)
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	return src
}

// DeactivatedPush persists an inactive Push Source.
func (f *Fixture) DeactivatedPush(name string) *domain.Source {
	f.t.Helper()
	src, err := domain.NewFetchableSource(name, domain.TypePush, map[string]any{}, uuid.NewString())
	require.NoError(f.t, err)
	require.NoError(f.t, src.Deactivate())
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	return src
}

// DeactivatedRSS persists an RSS Source created in the inactive state.
func (f *Fixture) DeactivatedRSS(name, feedURL string) *domain.Source {
	f.t.Helper()
	src, err := domain.NewRSSSource(name, feedURL)
	require.NoError(f.t, err)
	require.NoError(f.t, src.Deactivate())
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	return src
}

// PausedRSS persists an RSS Source, deactivates it, and updates storage so pause survives reopen.
func (f *Fixture) PausedRSS(name, feedURL string) *domain.Source {
	f.t.Helper()
	src, err := domain.NewRSSSource(name, feedURL)
	require.NoError(f.t, err)
	require.NoError(f.t, f.repo.CreateSource(context.Background(), src))
	require.NoError(f.t, src.Deactivate())
	require.NoError(f.t, f.repo.UpdateSource(context.Background(), src))
	return src
}
