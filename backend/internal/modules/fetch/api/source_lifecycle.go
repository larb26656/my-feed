package api

import (
	"context"

	"github.com/google/uuid"
)

// SourceLifecycle updates Fetch Jobs when a Source is created or deactivated.
//
//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_source_lifecycle.go -package=mocks . SourceLifecycle
type SourceLifecycle interface {
	QueueInitialJob(ctx context.Context, sourceID uuid.UUID) error
	HandleSourceDeactivated(ctx context.Context, sourceID uuid.UUID) error
}

// Deletion removes Fetch Jobs owned by a Source.
type Deletion interface {
	DeleteForSource(context.Context, uuid.UUID) error
}
