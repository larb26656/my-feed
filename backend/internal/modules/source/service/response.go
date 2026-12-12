package service

import "github.com/larb26656/my-feed/backend/internal/modules/source/domain"

type PinnedSources struct {
	Sources  []*domain.Source
	Revision int64
}
