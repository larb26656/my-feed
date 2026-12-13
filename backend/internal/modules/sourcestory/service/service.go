package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/repository"
)

type Service struct {
	entries entryapi.ActivityReader
	sources sourceapi.Reader
	seen    repository.Repository
}

type Story struct {
	ID             uuid.UUID
	Name           string
	ProfileImageID string
	recordedAt     time.Time
}

func New(entries entryapi.ActivityReader, sources sourceapi.Reader, seen repository.Repository) *Service {
	return &Service{entries: entries, sources: sources, seen: seen}
}

func (s *Service) List(ctx context.Context, now time.Time) ([]Story, error) {
	since := now.Add(-48 * time.Hour)
	entries, err := s.entries.ListRecentActivity(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("list story entries: %w", err)
	}
	if len(entries) == 0 {
		return []Story{}, nil
	}
	boundaries, err := s.seen.ListBoundaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list Source seen boundaries: %w", err)
	}
	latest := map[uuid.UUID]time.Time{}
	for _, e := range entries {
		if e.Sequence <= boundaries[e.SourceID] {
			continue
		}
		freshness := e.RecordedAt
		if e.PublishedAt != nil {
			freshness = *e.PublishedAt
		}
		if freshness.Before(since) || freshness.After(now) {
			continue
		}
		if prev, ok := latest[e.SourceID]; !ok || e.RecordedAt.After(prev) {
			latest[e.SourceID] = e.RecordedAt
		}
	}
	stories := make([]Story, 0, len(latest))
	if len(latest) == 0 {
		return stories, nil
	}
	sources, err := s.sources.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active Sources: %w", err)
	}
	for _, src := range sources {
		id := src.ID
		recorded, ok := latest[id]
		if !ok {
			continue
		}
		if !storyEligible(src) {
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

// storyEligible reports whether a Source can appear as a Source Story.
// Active Fetchable Sources, Push Sources, and Saved links qualify.
func storyEligible(src sourceapi.SourceRef) bool {
	if !src.Active || src.Type == "" {
		return false
	}
	return src.Type.IsFetchable() || src.Type.IsPush() || src.Type == sourceapi.SourceTypeManual
}

func (s *Service) Acknowledge(ctx context.Context, sourceID uuid.UUID, watermark int64) error {
	boundary, err := s.entries.ValidateWatermark(ctx, sourceID, watermark)
	if err != nil {
		return fmt.Errorf("validate Source watermark: %w", err)
	}
	if _, err := s.sources.Get(ctx, sourceID); err != nil {
		return fmt.Errorf("get Source: %w", err)
	}
	current, err := s.seen.Get(ctx, sourceID)
	if err != nil {
		return fmt.Errorf("get Source seen boundary: %w", err)
	}
	seen := domain.NewSeen(current)
	seen.Acknowledge(boundary)
	if err := s.seen.Acknowledge(ctx, sourceID, seen.Boundary()); err != nil {
		return fmt.Errorf("acknowledge Source snapshot: %w", err)
	}
	return nil
}
