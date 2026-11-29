package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

func (r *Repository) StoryEntries(ctx context.Context, since time.Time) ([]repository.StoryEntry, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT e.source_id, e.created_at, e.published_at, s.sequence FROM entries e JOIN entry_record_sequence s ON s.entry_id = e.id WHERE COALESCE(e.published_at, e.created_at) >= ?`, since.UnixNano())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []repository.StoryEntry
	for rows.Next() {
		var id string
		var recorded int64
		var published sql.NullInt64
		var sequence int64
		if err := rows.Scan(&id, &recorded, &published, &sequence); err != nil {
			return nil, err
		}
		sourceID, err := uuid.Parse(id)
		if err != nil {
			return nil, err
		}
		result = append(result, repository.StoryEntry{SourceID: sourceID, RecordedAt: time.Unix(0, recorded).UTC(), PublishedAt: nullableTime(published), Sequence: sequence})
	}
	return result, rows.Err()
}

func (r *Repository) SnapshotBoundary(ctx context.Context, sourceID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence),0) FROM entry_record_sequence WHERE source_id = ?`, sourceID.String()).Scan(&n)
	return n, err
}
