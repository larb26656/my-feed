//go:build integration
// +build integration

package service_test

import (
	"context"
	"sync"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
)

// linkIngest is a narrow ingest stub used by fetch integration tests.
type linkIngest struct {
	mu            sync.Mutex
	createdByLink map[string]bool
	calls         []ingestCall
}

func (f *linkIngest) IngestEntry(_ context.Context, in entryapi.IngestEntryInput) (*entryapi.IngestEntryResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, ingestCall{sourceID: in.SourceID, item: in})
	created, ok := f.createdByLink[in.Link]
	if !ok {
		created = true
	}
	return &entryapi.IngestEntryResult{Created: created}, nil
}
