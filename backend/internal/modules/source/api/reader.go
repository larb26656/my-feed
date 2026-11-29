package api

import (
	"context"

	"github.com/google/uuid"

	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
)

// SourceType is the type of a Source exposed by Reader.
type SourceType string

const (
	SourceTypeRSS     SourceType = SourceType(domain.TypeRSS)
	SourceTypeYouTube SourceType = SourceType(domain.TypeYouTube)
	SourceTypeMedium  SourceType = SourceType(domain.TypeMedium)
	SourceTypeBluesky SourceType = SourceType(domain.TypeBluesky)
	SourceTypePush    SourceType = SourceType(domain.TypePush)
	SourceTypeManual  SourceType = SourceType(domain.TypeManual)
)

// IsPush reports whether this is the fixed Push Source Type.
func (t SourceType) IsPush() bool {
	return domain.Type(t).IsPush()
}

// IsFetchable reports whether Sources of this type participate in Fetch Jobs.
func (t SourceType) IsFetchable() bool {
	return domain.Type(t).IsFetchable()
}

// SourceRef is the Source data exposed to other modules.
type SourceRef struct {
	Config           map[string]any
	ID               uuid.UUID
	Name             string
	Type             SourceType
	Active           bool
	RSSURL           string
	YouTubeChannelID string
}

// Reader provides Source data for Fetch.
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (*SourceRef, error)
	// ListActiveFetchable returns active fetchable Sources (excludes manual, push, and deactivated).
	ListActiveFetchable(ctx context.Context) ([]SourceRef, error)
}

// EntryReader provides Source lookups for Entry writes.
type EntryReader interface {
	Get(ctx context.Context, id uuid.UUID) (*SourceRef, error)
	GetManual(ctx context.Context) (*SourceRef, error)
	// ListActivePush returns active Push Sources (excludes deactivated and non-push).
	ListActivePush(ctx context.Context) ([]SourceRef, error)
}
