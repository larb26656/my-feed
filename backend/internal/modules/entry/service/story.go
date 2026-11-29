package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
)

func (s *Service) StoryEntries(ctx context.Context, since time.Time) ([]entryapi.StoryEntry, error) {
	rows, err := s.repo.StoryEntries(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("list story entries: %w", err)
	}
	out := make([]entryapi.StoryEntry, 0, len(rows))
	for _, row := range rows {
		out = append(out, entryapi.StoryEntry{SourceID: row.SourceID, RecordedAt: row.RecordedAt, PublishedAt: row.PublishedAt, Sequence: row.Sequence})
	}
	return out, nil
}

func (s *Service) SnapshotBoundary(ctx context.Context, id uuid.UUID) (int64, error) {
	boundary, err := s.repo.SnapshotBoundary(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("get snapshot boundary: %w", err)
	}
	return boundary, nil
}
