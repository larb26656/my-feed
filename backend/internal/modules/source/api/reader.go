package api

import (
	"context"

	"github.com/google/uuid"

	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

// SourceType is the type of a Source exposed by Reader.
type SourceType string

const (
	SourceTypeRSS     SourceType = SourceType(domain.TypeRSS)
	SourceTypeYouTube SourceType = SourceType(domain.TypeYouTube)
	SourceTypeMedium  SourceType = SourceType(domain.TypeMedium)
	SourceTypeBluesky SourceType = SourceType(domain.TypeBluesky)
	SourceTypeDevto   SourceType = "devto"
	SourceTypePush    SourceType = SourceType(domain.TypePush)
	SourceTypeManual  SourceType = SourceType(domain.TypeManual)
)

// Known reports whether value is a Source type the product can filter on.
func (t SourceType) Known() bool {
	switch t {
	case SourceTypeRSS, SourceTypeYouTube, SourceTypeMedium, SourceTypeBluesky, SourceTypeDevto, SourceTypePush, SourceTypeManual:
		return true
	default:
		return false
	}
}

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
	ProfileImageID   string
	Type             SourceType
	Active           bool
	RSSURL           string
	YouTubeChannelID string
}

// AcceptsPushSubmission reports whether this Source may receive a push submission now.
func (s SourceRef) AcceptsPushSubmission() error {
	if !s.Type.IsPush() {
		return apperr.InvalidInput.New("destination must be a Push Source")
	}
	if !s.Active {
		return domain.ErrSourceDeactivated.New("cannot submit to a deactivated Push Source")
	}
	return nil
}

// Reader provides Source data to other modules.
type Reader interface {
	// ListActive returns all active Sources, regardless of type.
	ListActive(ctx context.Context) ([]SourceRef, error)
	Get(ctx context.Context, id uuid.UUID) (*SourceRef, error)
	// ListActiveFetchable returns active fetchable Sources (excludes manual, push, and deactivated).
	ListActiveFetchable(ctx context.Context) ([]SourceRef, error)
}

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_reader.go -package=mocks . Reader
//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_entry_reader.go -package=mocks . EntryReader

// EntryReader provides Source lookups for Entry writes.
type EntryReader interface {
	Get(ctx context.Context, id uuid.UUID) (*SourceRef, error)
	GetManual(ctx context.Context) (*SourceRef, error)
	// ListActivePush returns active Push Sources (excludes deactivated and non-push).
	ListActivePush(ctx context.Context) ([]SourceRef, error)
}
