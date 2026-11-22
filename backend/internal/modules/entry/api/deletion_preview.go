package api

import (
	"context"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

// DeletionPreview counts Entries affected by a Source deletion, capped at 100.
type DeletionPreview interface {
	CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error)
}

type Deletion interface {
	DeleteForSource(context.Context, uuid.UUID) error
}
type TransactionalDeletion interface {
	WithDeletionTx(database.Transaction) Deletion
}
