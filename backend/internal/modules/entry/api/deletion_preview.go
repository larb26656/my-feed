package api

import (
	"context"

	"github.com/google/uuid"
)

// DeletionPreview counts Entries affected by a Source deletion, capped at 100.
type DeletionPreview interface {
	CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error)
}
