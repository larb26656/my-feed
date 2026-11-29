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
}
type StoryReader interface {
	StoryEntries(context.Context) ([]StoryEntry, error)
}
