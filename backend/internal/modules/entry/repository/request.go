package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"
)

// EntryListCursor is the decoded position in the ordered Entry stream.
type EntryListCursor struct {
	CreatedAt   time.Time  `json:"createdAt"`
	PublishedAt *time.Time `json:"publishedAt"`
	SavedAt     *time.Time `json:"savedAt"`
	ID          uuid.UUID  `json:"id"`
}

type EntryListSort struct {
	CreatedAtSort   sortoption.Direction `json:"createdAtSort"`
	PublishedAtSort sortoption.Direction `json:"publishedAtSort"`
	SavedAtSort     sortoption.Direction `json:"savedAtSort"`
}

type EntryListCriteria struct {
	SourceID   *uuid.UUID `json:"sourceId"`
	SourceType *string    `json:"sourceType"`
	Unread     bool       `json:"unread"`
	SavedOnly  bool       `json:"savedOnly"`
}

// BalancedFeedCursor is the decoded position and snapshot of the balanced Feed.
type BalancedFeedCursor struct {
	Initial time.Time `json:"initial"`
	Group   int       `json:"group"`
	Score   int64     `json:"score"`
	SortAt  time.Time `json:"sortAt"`
	ID      uuid.UUID `json:"id"`
}

type BalancedRow struct {
	Entry    *domain.Entry
	Position BalancedFeedCursor
}

// SelectionFilter defines the shared eligibility rules for agent discovery and picks.
type SelectionFilter struct {
	Start, End time.Time
	SourceIDs  []uuid.UUID
	UnreadOnly bool
}
