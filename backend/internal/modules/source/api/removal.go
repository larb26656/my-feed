package api

import (
	"context"

	"github.com/google/uuid"
)

// SourceRemover permanently deletes a Source and its owned Entries.
type SourceRemover interface {
	DeleteSource(ctx context.Context, id uuid.UUID) error
}

// SourceDeletionPreview reports how many Entries a Source deletion would remove.
type SourceDeletionPreview interface {
	CountForSourceDeletion(ctx context.Context, id uuid.UUID) (int, error)
}

// DeletionSourceReader loads Source identity needed before counting deletion impact.
type DeletionSourceReader interface {
	GetDeletionSource(ctx context.Context, id uuid.UUID) (SourceType, error)
}
