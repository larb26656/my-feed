// Package entry provides canonical Entry fixtures for Persistence, HTTP, and MCP tests.
package entry

import (
	"context"
	"testing"

	"github.com/google/uuid"
	entrysqlite "github.com/larb26656/my-feed/backend/internal/modules/entry/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

// Fixture creates Entries the owning module’s way and composes the Source canonical fixture.
type Fixture struct {
	t       testing.TB
	repo    *entrysqlite.Repository
	sources *sourcefix.Fixture
}

// New returns a canonical Entry fixture bound to pool.
func New(t testing.TB, pool *database.Pool) *Fixture {
	t.Helper()
	return &Fixture{
		t:       t,
		repo:    entrysqlite.NewRepository(pool),
		sources: sourcefix.New(t, pool),
	}
}

// Sources returns the canonical Source fixture for consumer aliases and Arrange setup.
func (f *Fixture) Sources() *sourcefix.Fixture {
	return f.sources
}

// Repo exposes the sqlite Entry repository for assertions and Act calls in Persistence tests.
func (f *Fixture) Repo() *entrysqlite.Repository {
	return f.repo
}

// Create persists an Entry on sourceID with the given metadata.
func (f *Fixture) Create(sourceID uuid.UUID, meta domain.EntryMetadata) *domain.Entry {
	f.t.Helper()
	e, err := domain.NewEntry(sourceID, meta)
	require.NoError(f.t, err)
	created, err := f.repo.CreateEntry(context.Background(), e)
	require.NoError(f.t, err)
	return created
}
