package repository

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
)

type Repository interface {
	SavePins(context.Context, []uuid.UUID, int64) error
	GetPins(context.Context) ([]uuid.UUID, int64, error)
	CreateSource(ctx context.Context, s *domain.Source) error
	GetSourceByID(ctx context.Context, id uuid.UUID) (*domain.Source, error)
	GetManualSource(ctx context.Context) (*domain.Source, error)
	ListSources(ctx context.Context, filter ListSourcesFilter) ([]*domain.Source, error)
	ListSourcesPage(ctx context.Context, criteria SourceListCriteria, sort SourceListSort, page SourcePage) ([]*domain.Source, int64, error)
	UpdateSource(ctx context.Context, s *domain.Source) error
	SetProfileImage(ctx context.Context, id uuid.UUID, imageID string) error
	DeleteForSource(ctx context.Context, id uuid.UUID) error
}
