package service

import (
	"context"

	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
)

type Preview struct {
	source  sourceapi.DeletionSourceReader
	entries entryapi.DeletionPreview
}

func NewPreview(source sourceapi.DeletionSourceReader, entries entryapi.DeletionPreview) *Preview {
	return &Preview{source, entries}
}

func (p *Preview) CountForSourceDeletion(ctx context.Context, id uuid.UUID) (int, error) {
	_, err := p.source.GetDeletionSource(ctx, id)
	if err != nil {
		return 0, err
	}
	return p.entries.CountForSourceDeletion(ctx, id)
}
