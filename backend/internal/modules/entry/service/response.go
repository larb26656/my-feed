package service

import "github.com/larb26656/my-feed/backend/internal/modules/entry/domain"

const (
	// SubmitOutcomeCreated is returned when a Push Source submission wrote a new Entry.
	SubmitOutcomeCreated = "created"
	// SubmitOutcomeAlreadyExists is returned when the URL already belongs to an Entry.
	SubmitOutcomeAlreadyExists = "already_exists"
)

// SaveLinkResult is the outcome of recording a link on the manual Source.
// Created is true only when a new Entry was written; metadata refresh is false.
type SaveLinkResult struct {
	Entry   *domain.Entry
	Created bool
}

// BookmarkLinkResult is the outcome of bookmarking a link.
// Created is true only when a new Entry was written.
type BookmarkLinkResult struct {
	Entry   *domain.Entry
	Created bool
}

// IngestEntryResult is the outcome of recording an Entry through ingest.
// Created is true only when a new Entry was written; metadata refresh is false.
type IngestEntryResult struct {
	Entry   *domain.Entry
	Created bool
}

// SubmitToPushSourceResult is the outcome of submitting to a Push Source.
// Outcome is created or already_exists; already_exists never refreshes metadata or Source.
type SubmitToPushSourceResult struct {
	Entry   *domain.Entry
	Outcome string
}

type ListEntriesResult struct {
	Watermark  *int64
	Entries    []*domain.Entry
	NextCursor *string
}
