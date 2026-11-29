package service

import (
	"context"
	"fmt"
	"time"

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
