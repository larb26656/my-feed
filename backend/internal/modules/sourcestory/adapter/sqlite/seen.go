package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

type Repository struct{ q database.Executor }

func NewRepository(q database.Executor) *Repository { return &Repository{q: q} }
func (r *Repository) Acknowledge(ctx context.Context, sourceID uuid.UUID, boundary int64) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO source_story_seen(source_id, boundary) VALUES (?, ?) ON CONFLICT(source_id) DO UPDATE SET boundary = MAX(boundary, excluded.boundary)`, sourceID.String(), boundary)
	if err != nil {
		return fmt.Errorf("acknowledge Source snapshot: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, sourceID uuid.UUID) (int64, error) {
	var boundary int64
	err := r.q.QueryRowContext(ctx, `SELECT boundary FROM source_story_seen WHERE source_id = ?`, sourceID.String()).Scan(&boundary)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get Source seen boundary: %w", err)
	}
	return boundary, nil
}

func (r *Repository) ListBoundaries(ctx context.Context) (map[uuid.UUID]int64, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT source_id, boundary FROM source_story_seen`)
	if err != nil {
		return nil, fmt.Errorf("list Source seen boundaries: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := make(map[uuid.UUID]int64)
	for rows.Next() {
		var rawID string
		var boundary int64
		if err := rows.Scan(&rawID, &boundary); err != nil {
			return nil, fmt.Errorf("scan Source seen boundary: %w", err)
		}
		id, err := uuid.Parse(rawID)
		if err != nil {
			return nil, fmt.Errorf("parse Source seen ID: %w", err)
		}
		out[id] = boundary
	}
	return out, rows.Err()
}
