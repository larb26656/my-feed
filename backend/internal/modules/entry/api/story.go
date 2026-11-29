package api

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// StoryEntry supplies the data Source Story needs to evaluate recent activity.
type StoryEntry struct {
	SourceID    uuid.UUID
	RecordedAt  time.Time
	PublishedAt *time.Time
	Sequence    int64
}
type StoryReader interface {
	StoryEntries(context.Context, time.Time) ([]StoryEntry, error)
	SnapshotBoundary(context.Context, uuid.UUID) (int64, error)
}
