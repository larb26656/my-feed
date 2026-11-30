package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
)

func (s *Service) GetPins(ctx context.Context) (*PinnedSources, error) {
	var out *PinnedSources
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		ids, revision, err := s.repo.GetPins(ctx)
		if err != nil {
			return err
		}
		out = &PinnedSources{Sources: make([]*domain.Source, 0, len(ids)), Revision: revision}
		for _, id := range ids {
			src, err := s.repo.GetSourceByID(ctx, id)
			if err != nil {
				return err
			}
			out.Sources = append(out.Sources, src)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read pinned Sources: %w", err)
	}
	return out, nil
}

func (s *Service) PinSource(ctx context.Context, id uuid.UUID) (*PinnedSources, error) {
	var out *PinnedSources
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		src, err := s.repo.GetSourceByID(ctx, id)
		if err != nil {
			return err
		}
		if !src.Active {
			return domain.ErrSourceDeactivated.New("Only active Sources can be pinned")
		}
		ids, revision, err := s.repo.GetPins(ctx)
		if err != nil {
			return err
		}
		pins := domain.NewPins(ids, revision)
		if err := pins.Pin(id); err != nil {
			return err
		}
		if pins.Revision() != revision {
			if err := s.repo.SavePins(ctx, pins.IDs(), pins.Revision()); err != nil {
				return err
			}
		}
		out, err = s.GetPins(ctx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("pin Source: %w", err)
	}
	return out, nil
}

func (s *Service) UnpinSource(ctx context.Context, id uuid.UUID) (*PinnedSources, error) {
	var out *PinnedSources
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := s.repo.GetSourceByID(ctx, id); err != nil {
			return err
		}
		if err := s.removePin(ctx, id); err != nil {
			return err
		}
		var err error
		out, err = s.GetPins(ctx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("unpin Source: %w", err)
	}
	return out, nil
}

func (s *Service) removePin(ctx context.Context, id uuid.UUID) error {
	ids, revision, err := s.repo.GetPins(ctx)
	if err != nil {
		return err
	}
	pins := domain.NewPins(ids, revision)
	pins.Unpin(id)
	if pins.Revision() == revision {
		return nil
	}
	return s.repo.SavePins(ctx, pins.IDs(), pins.Revision())
}

func (s *Service) ReplacePins(ctx context.Context, ids []uuid.UUID, revision int64) (*PinnedSources, error) {
	var out *PinnedSources
	err := s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		current, currentRevision, err := s.repo.GetPins(ctx)
		if err != nil {
			return err
		}
		pins := domain.NewPins(current, currentRevision)
		if err := pins.Replace(ids, revision); err != nil {
			return err
		}
		for _, id := range ids {
			src, err := s.repo.GetSourceByID(ctx, id)
			if err != nil {
				return err
			}
			if !src.Active {
				return domain.ErrSourceDeactivated.New("Only active Sources can be pinned")
			}
		}
		if pins.Revision() != currentRevision {
			if err := s.repo.SavePins(ctx, pins.IDs(), pins.Revision()); err != nil {
				return err
			}
		}
		out, err = s.GetPins(ctx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("replace pinned Sources: %w", err)
	}
	return out, nil
}
