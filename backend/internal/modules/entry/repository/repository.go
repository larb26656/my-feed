package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

type Repository interface {
	PickEntries(ctx context.Context, filter SelectionFilter, limit int) ([]*domain.Entry, error)
	ListSourceEntryCounts(ctx context.Context, filter SelectionFilter, after string, limit int) ([]SourceEntryCount, error)
	CreateEntry(ctx context.Context, e *domain.Entry) (*domain.Entry, error)
	// CreateEntryForActivePush inserts only when sources.id is an active push destination.
	CreateEntryForActivePush(ctx context.Context, e *domain.Entry) (*domain.Entry, error)
	GetEntryByID(ctx context.Context, id uuid.UUID) (*domain.Entry, error)
	GetEntryByLink(ctx context.Context, link string) (*domain.Entry, error)
	ListEntries(ctx context.Context, after *EntryListCursor, criteria EntryListCriteria, sort EntryListSort, limit int) ([]*domain.Entry, error)
	ListRecentActivity(ctx context.Context, since time.Time) ([]EntryActivity, error)
	SnapshotBoundary(ctx context.Context, sourceID uuid.UUID) (int64, error)
	ListBalanced(ctx context.Context, initial time.Time, after *BalancedFeedCursor, limit int) ([]BalancedRow, error)
	CountSavedEntries(ctx context.Context) (int, error)
	CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error)
	UpdateEntry(ctx context.Context, e *domain.Entry) (*domain.Entry, error)
	DeleteEntry(ctx context.Context, id uuid.UUID) error
	DeleteForSource(ctx context.Context, id uuid.UUID) error
}
