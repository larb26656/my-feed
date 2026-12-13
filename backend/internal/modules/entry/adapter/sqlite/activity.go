package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

func (r *Repository) ListRecentActivity(ctx context.Context, since time.Time) ([]repository.EntryActivity, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT e.source_id, e.created_at, e.published_at, s.sequence FROM entries e JOIN entry_record_sequence s ON s.entry_id = e.id WHERE COALESCE(e.published_at, e.created_at) >= ?`, since.UnixNano())
	if err != nil {
		return nil, fmt.Errorf("query recent entry activity: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var result []repository.EntryActivity
	for rows.Next() {
		var id string
		var recorded int64
		var published sql.NullInt64
		var sequence int64
		if err := rows.Scan(&id, &recorded, &published, &sequence); err != nil {
			return nil, fmt.Errorf("scan entry activity: %w", err)
		}
		sourceID, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("parse activity Source ID: %w", err)
		}
		result = append(result, repository.EntryActivity{SourceID: sourceID, RecordedAt: time.Unix(0, recorded).UTC(), PublishedAt: nullableTime(published), Sequence: sequence})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entry activity: %w", err)
	}
	return result, nil
}

func (r *Repository) SnapshotBoundary(ctx context.Context, sourceID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRowContext(ctx, `SELECT COALESCE((SELECT boundary FROM source_entry_sequence WHERE source_id = ?), 0)`, sourceID.String()).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("get snapshot boundary: %w", err)
	}
	return n, nil
}
