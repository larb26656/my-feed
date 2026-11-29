package api

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Source is the public snapshot returned by lifecycle operations.
type Source struct {
	Config           map[string]any
	ProfileImageID   string
	ID               uuid.UUID
	Name             string
	Type             SourceType
	RSSURL           string
	YouTubeChannelID string
	Active           bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreateSourceInput struct {
	Config map[string]any
	Name   string
	Type   string
}

// Lifecycle exposes the Source operations that participate in cross-module transactions.
//
//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_lifecycle.go -package=mocks . Lifecycle
type Lifecycle interface {
	CreateSource(ctx context.Context, in CreateSourceInput) (*Source, error)
	DeactivateSource(ctx context.Context, id uuid.UUID) (*Source, error)
}

// Deletion provides Source-owned operations for Source Deletion.
type Deletion interface {
	PrepareDeletion(context.Context, uuid.UUID) error
	DeleteForSource(context.Context, uuid.UUID) error
}
