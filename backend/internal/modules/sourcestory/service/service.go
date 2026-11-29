package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/repository"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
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
	latest := map[uuid.UUID]time.Time{}
	boundaries := map[uuid.UUID]int64{}
	for _, e := range entries {
		boundary, ok := boundaries[e.SourceID]
		if !ok {
			boundary, err = s.seen.Get(ctx, e.SourceID)
			if err != nil {
				return nil, fmt.Errorf("get Source seen boundary: %w", err)
			}
			boundaries[e.SourceID] = boundary
		}
		if e.Sequence <= boundary {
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
	for id, recorded := range latest {
		src, err := s.sources.Get(ctx, id)
		if err != nil {
			var appErr *apperr.AppError
			if errors.As(err, &appErr) && appErr.Kind == apperr.KindNotFound {
				continue
			}
			return nil, fmt.Errorf("get story Source: %w", err)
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

func (s *Service) Acknowledge(ctx context.Context, sourceID uuid.UUID, token string) error {
	boundary, err := s.entries.ValidateWatermark(ctx, sourceID, token)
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
