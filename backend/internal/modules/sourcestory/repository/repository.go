package repository

import (
	"context"

	"github.com/google/uuid"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_repository.go -package=mocks . Repository

type Repository interface {
	// ListBoundaries returns stored boundaries keyed by Source ID; absent IDs have boundary zero.
	ListBoundaries(context.Context) (map[uuid.UUID]int64, error)
	Get(context.Context, uuid.UUID) (int64, error)
	Acknowledge(context.Context, uuid.UUID, int64) error
}
