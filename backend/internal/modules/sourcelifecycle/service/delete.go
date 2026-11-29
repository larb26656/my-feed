package service

import (
	"context"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	fetchapi "github.com/larb26656/my-feed/backend/internal/modules/fetch/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

type Deletion struct {
	db      database.Transactor
	source  sourceapi.Deletion
	entries entryapi.Deletion
	fetch   fetchapi.Deletion
}

func NewDeletion(db database.Transactor, source sourceapi.Deletion, entries entryapi.Deletion, fetch fetchapi.Deletion) *Deletion {
	return &Deletion{db, source, entries, fetch}
}

func (s *Deletion) DeleteSource(ctx context.Context, id uuid.UUID) error {
	return s.db.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.source.PrepareDeletion(ctx, id); err != nil {
			return err
		}
		if err := s.fetch.DeleteForSource(ctx, id); err != nil {
			return err
		}
		if err := s.entries.DeleteForSource(ctx, id); err != nil {
			return err
		}
		return s.source.DeleteForSource(ctx, id)
	})
}
