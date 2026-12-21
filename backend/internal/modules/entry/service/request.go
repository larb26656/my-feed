package service

import (
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

type SaveLinkInput struct {
	Body        string
	Title       string
	Link        string
	Description string
	Thumbnail   *string
	PublishedAt *time.Time
}

// BookmarkLinkInput is a link to fetch and record on the target Source when new.
// MarkSaved defaults to true; false preserves existing Saved state.
// Title and Description override fetched page metadata when non-empty after trimming.
// A zero SourceID records the Entry on the manual Saved links Source.
// A non-zero SourceID must name an active Push Source.
type BookmarkLinkInput struct {
	MarkSaved   *bool
	SourceID    uuid.UUID
	Title       string
	Link        string
	Description string
}

// SubmitToPushSourceInput is an Entry submission to an active Push Source.
// At least one of Body or Link is required. Linkless submissions always create a new Entry.
type SubmitToPushSourceInput struct {
	Thumbnail   *string
	PublishedAt *time.Time
	SourceID    uuid.UUID
	Title       string
	Link        string
	Description string
	Body        string
}

// ReplaceEntryBodyInput replaces the Markdown body of an existing Entry from any Source.
type ReplaceEntryBodyInput struct {
	EntryID uuid.UUID
	Body    string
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
