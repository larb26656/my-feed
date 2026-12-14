package repository

import (
	"time"

	"github.com/google/uuid"
)

type EntryActivity struct {
	SourceID    uuid.UUID
	RecordedAt  time.Time
	PublishedAt *time.Time
	Sequence    int64
}

type SourceEntryCount struct {
	SourceID uuid.UUID
	Name     string
	Count    int
}
