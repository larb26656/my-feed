package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/cursor"
)

type SelectionInput struct {
	Start, End time.Time
	SourceIDs  []uuid.UUID
	UnreadOnly bool
}
type SourceCountsResult struct {
	Sources    []repository.SourceEntryCount
	NextCursor *string
}
type selectionCursor struct {
	Filter  repository.SelectionFilter
	After   string
	Version int
}

func (s *Service) selectionFilter(ctx context.Context, in SelectionInput) (repository.SelectionFilter, error) {
	if in.Start.IsZero() || in.End.IsZero() || !in.Start.Before(in.End) {
		return repository.SelectionFilter{}, apperr.InvalidInput.New("start must be before end")
	}
	f := repository.SelectionFilter{Start: in.Start.UTC(), End: in.End.UTC(), UnreadOnly: in.UnreadOnly}
	if in.SourceIDs != nil {
		if len(in.SourceIDs) == 0 {
			return f, apperr.InvalidInput.New("sourceIds must not be empty")
		}
		seen := map[uuid.UUID]bool{}
		f.SourceIDs = make([]uuid.UUID, 0, len(in.SourceIDs))
		for _, id := range in.SourceIDs {
			if seen[id] {
				continue
			}
			seen[id] = true
			_, err := s.sources.Get(ctx, id)
			if err != nil {
				var ae *apperr.AppError
				if errors.As(err, &ae) && ae.Kind == apperr.KindNotFound {
					return f, apperr.InvalidInput.New("unknown sourceId: " + id.String())
				}
				return f, err
			}
			f.SourceIDs = append(f.SourceIDs, id)
		}
		sort.Slice(f.SourceIDs, func(i, j int) bool { return f.SourceIDs[i].String() < f.SourceIDs[j].String() })
	}
	return f, nil
}

func (s *Service) PickEntries(ctx context.Context, in SelectionInput, count int) ([]*domain.Entry, error) {
	if count < 1 || count > 100 {
		return nil, apperr.InvalidInput.New("count must be between 1 and 100")
	}
	f, err := s.selectionFilter(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.PickEntries(ctx, f, count)
}

func (s *Service) ListSourceEntryCounts(ctx context.Context, in SelectionInput, size int, token string) (*SourceCountsResult, error) {
	if size < 1 || size > 100 {
		return nil, apperr.InvalidInput.New("pageSize must be between 1 and 100")
	}
	f, err := s.selectionFilter(ctx, in)
	if err != nil {
		return nil, err
	}
	after := ""
	if token != "" {
		var c selectionCursor
		if cursor.Decode(token, &c) != nil || c.Version != 1 || c.After == "" {
			return nil, apperr.InvalidInput.New("invalid cursor")
		}
		if c.Filter.Start != f.Start || c.Filter.End != f.End || c.Filter.UnreadOnly != f.UnreadOnly || len(c.Filter.SourceIDs) != len(f.SourceIDs) || (c.Filter.SourceIDs == nil) != (f.SourceIDs == nil) {
			return nil, apperr.InvalidInput.New("cursor does not match criteria")
		}
		for i := range f.SourceIDs {
			if c.Filter.SourceIDs[i] != f.SourceIDs[i] {
				return nil, apperr.InvalidInput.New("cursor does not match criteria")
			}
		}
		after = c.After
	}
	rows, err := s.repo.ListSourceEntryCounts(ctx, f, after, size+1)
	if err != nil {
		return nil, err
	}
	out := &SourceCountsResult{Sources: rows}
	if len(rows) > size {
		out.Sources = rows[:size]
		t, err := cursor.Encode(selectionCursor{Filter: f, After: rows[size-1].SourceID.String(), Version: 1})
		if err != nil {
			return nil, err
		}
		out.NextCursor = &t
	}
	return out, nil
}
