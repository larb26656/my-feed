package service

import (
	"context"
	"fmt"
	"time"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
)

func (s *Service) ListRecentActivity(ctx context.Context, since time.Time) ([]entryapi.EntryActivity, error) {
	rows, err := s.repo.ListRecentActivity(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("list recent entry activity: %w", err)
	}
	out := make([]entryapi.EntryActivity, 0, len(rows))
	for _, row := range rows {
		out = append(out, entryapi.EntryActivity{SourceID: row.SourceID, RecordedAt: row.RecordedAt, PublishedAt: row.PublishedAt, Sequence: row.Sequence})
	}
	return out, nil
}
