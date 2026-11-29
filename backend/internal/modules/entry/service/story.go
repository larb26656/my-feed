package service

import (
	"context"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

func (s *Service) StoryEntries(ctx context.Context) ([]entryapi.StoryEntry, error) {
	var out []entryapi.StoryEntry
	var after *repository.EntryListCursor
	for {
		rows, err := s.repo.ListEntries(ctx, after, repository.EntryListCriteria{}, repository.EntryListSort{}, 500)
		if err != nil {
			return nil, err
		}
		for _, e := range rows {
			out = append(out, entryapi.StoryEntry{SourceID: e.SourceID, RecordedAt: e.CreatedAt, PublishedAt: e.PublishedAt})
		}
		if len(rows) < 500 {
			return out, nil
		}
		last := rows[len(rows)-1]
		after = &repository.EntryListCursor{ID: last.ID, CreatedAt: last.CreatedAt}
	}
}
