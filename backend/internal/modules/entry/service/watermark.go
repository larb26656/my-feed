package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

func (s *Service) ValidateWatermark(ctx context.Context, sourceID uuid.UUID, boundary int64) (int64, error) {
	if sourceID == uuid.Nil || boundary < 0 {
		return 0, apperr.InvalidInput.New("invalid Source watermark")
	}
	latest, err := s.repo.SnapshotBoundary(ctx, sourceID)
	if err != nil {
		return 0, fmt.Errorf("get snapshot boundary: %w", err)
	}
	if boundary > latest {
		return 0, apperr.InvalidInput.New("invalid Source watermark")
	}
	return boundary, nil
}
