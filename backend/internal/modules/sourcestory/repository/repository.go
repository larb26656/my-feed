package repository

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Get(context.Context, uuid.UUID) (int64, error)
	Acknowledge(context.Context, uuid.UUID, int64) error
}
