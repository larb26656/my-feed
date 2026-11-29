package api

import (
	"context"

	"github.com/google/uuid"
)

// DeletionPreview counts Entries affected by a Source deletion, capped at 100.
type DeletionPreview interface {
	CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error)
}

// Deletion removes Entries owned by a Source.
type Deletion interface {
	DeleteForSource(context.Context, uuid.UUID) error
}
