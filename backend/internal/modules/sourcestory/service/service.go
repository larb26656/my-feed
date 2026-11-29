package service

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
)

type Service struct {
	entries entryapi.StoryReader
	sources sourceapi.Reader
}
type Story struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	ProfileImageID string    `json:"profileImageId,omitempty"`
	recordedAt     time.Time
}

func New(entries entryapi.StoryReader, sources sourceapi.Reader) *Service {
	return &Service{entries: entries, sources: sources}
}

func (s *Service) List(ctx context.Context, now time.Time) ([]Story, error) {
	entries, err := s.entries.StoryEntries(ctx)
	if err != nil {
		return nil, err
	}
	latest := map[uuid.UUID]time.Time{}
	for _, e := range entries {
		freshness := e.RecordedAt
		if e.PublishedAt != nil {
			freshness = *e.PublishedAt
		}
		if freshness.Before(now.Add(-48 * time.Hour)) {
			continue
		}
		if prev, ok := latest[e.SourceID]; !ok || e.RecordedAt.After(prev) {
			latest[e.SourceID] = e.RecordedAt
		}
	}
	stories := make([]Story, 0, len(latest))
	for id, recorded := range latest {
		src, err := s.sources.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if !src.Active || (!src.Type.IsFetchable() && !src.Type.IsPush()) {
			continue
		}
		stories = append(stories, Story{ID: id, Name: src.Name, ProfileImageID: src.ProfileImageID, recordedAt: recorded})
	}
	sort.Slice(stories, func(i, j int) bool {
		if stories[i].recordedAt.Equal(stories[j].recordedAt) {
			return stories[i].ID.String() < stories[j].ID.String()
		}
		return stories[i].recordedAt.After(stories[j].recordedAt)
	})
	return stories, nil
}
