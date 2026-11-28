package service

import (
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

type SaveLinkInput struct {
	Title       string
	Link        string
	Description string
	Thumbnail   *string
	PublishedAt *time.Time
}

// SubmitToPushSourceInput is a URL Entry submission to an active Push Source.
type SubmitToPushSourceInput struct {
	SourceID    uuid.UUID
	Title       string
	Link        string
	Description string
}

type IngestEntryInput = entryapi.IngestEntryInput

type ListFeedInput struct {
	Mode     string
	PageSize int
	Cursor   string
}

type ListEntriesInput struct {
	Cursor   *string
	PageSize *int
	Criteria repository.EntryListCriteria
	Sort     repository.EntryListSort
}
