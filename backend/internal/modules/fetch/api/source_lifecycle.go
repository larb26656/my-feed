package api

import (
	"context"

	"github.com/google/uuid"
)

// SourceLifecycle updates Fetch Jobs when a Source is created or deactivated.
type SourceLifecycle interface {
	QueueInitialJob(ctx context.Context, sourceID uuid.UUID) error
	HandleSourceDeactivated(ctx context.Context, sourceID uuid.UUID) error
}

// Deletion removes Fetch Jobs owned by a Source.
type Deletion interface {
	DeleteForSource(context.Context, uuid.UUID) error
}
