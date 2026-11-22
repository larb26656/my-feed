package api

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

// Source is the public snapshot returned by lifecycle operations.
type Source struct {
	ProfileImageID   string
	ID               uuid.UUID
	Name             string
	Type             SourceType
	RSSURL           string
	YouTubeChannelID string
	Active           bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreateSourceInput struct {
	Name             string
	Type             string
	RSSURL           string
	YouTubeChannelID string
}

// Lifecycle exposes the Source operations that participate in cross-module transactions.
type Lifecycle interface {
	CreateSource(ctx context.Context, in CreateSourceInput) (*Source, error)
	DeactivateSource(ctx context.Context, id uuid.UUID) (*Source, error)
}

// TransactionalLifecycle can bind Source operations to a caller-owned transaction.
type TransactionalLifecycle interface {
	Lifecycle
	WithTx(tx database.Transaction) Lifecycle
}

// Deletion provides Source-owned operations within the caller's transaction.
type Deletion interface {
	PrepareDeletion(context.Context, uuid.UUID) (string, error)
	DeleteForSource(context.Context, uuid.UUID) error
}
type TransactionalDeletion interface {
	WithDeletionTx(database.Transaction) Deletion
	CleanupDeletedImage(context.Context, string)
}
