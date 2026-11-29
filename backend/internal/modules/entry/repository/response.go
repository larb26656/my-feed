package repository

import (
	"time"

	"github.com/google/uuid"
)

type StoryEntry struct {
	SourceID    uuid.UUID
	RecordedAt  time.Time
	PublishedAt *time.Time
	Sequence    int64
}
