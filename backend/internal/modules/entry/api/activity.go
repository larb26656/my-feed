package api

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// EntryActivity describes recorded Entry activity for a Source.
type EntryActivity struct {
	SourceID    uuid.UUID
	RecordedAt  time.Time
	PublishedAt *time.Time
	Sequence    int64
}

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_activity_reader.go -package=mocks . ActivityReader

type ActivityReader interface {
	ListRecentActivity(context.Context, time.Time) ([]EntryActivity, error)
	ValidateWatermark(context.Context, uuid.UUID, string) (int64, error)
}
