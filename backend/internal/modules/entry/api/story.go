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

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_story_reader.go -package=mocks . StoryReader

type StoryReader interface {
	StoryEntries(context.Context, time.Time) ([]StoryEntry, error)
	ValidateWatermark(context.Context, uuid.UUID, string) (int64, error)
}
