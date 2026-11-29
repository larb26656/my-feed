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
	source  sourceapi.TransactionalDeletion
	entries entryapi.TransactionalDeletion
	fetch   fetchapi.TransactionalDeletion
}

func NewDeletion(db database.Transactor, source sourceapi.TransactionalDeletion, entries entryapi.TransactionalDeletion, fetch fetchapi.TransactionalDeletion) *Deletion {
	return &Deletion{db, source, entries, fetch}
}

func (s *Deletion) DeleteSource(ctx context.Context, id uuid.UUID) error {
	var image string
	err := s.db.WithinTransaction(ctx, func(ctx context.Context, tx database.Transaction) error {
		src := s.source.WithDeletionTx(tx)
		var err error
		image, err = src.PrepareDeletion(ctx, id)
		if err != nil {
			return err
		}
		if err = s.fetch.WithDeletionTx(tx).DeleteForSource(ctx, id); err != nil {
			return err
		}
		if err = s.entries.WithDeletionTx(tx).DeleteForSource(ctx, id); err != nil {
			return err
		}
		return src.DeleteForSource(ctx, id)
	})
	if err != nil {
		return err
	}
	s.source.CleanupDeletedImage(ctx, image)
	return nil
}
