package sqlite

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
)

func (r *Repository) GetPins(ctx context.Context) ([]uuid.UUID, int64, error) {
	var revision int64
	if err := r.q.QueryRowContext(ctx, `SELECT revision FROM source_pin_state WHERE id = 1`).Scan(&revision); err != nil {
		return nil, 0, fmt.Errorf("read pinned Sources: %w", err)
	}
	rows, err := r.q.QueryContext(ctx, `SELECT source_id FROM source_pins ORDER BY position`)
	if err != nil {
		return nil, 0, fmt.Errorf("read pinned Sources: %w", err)
	}
	defer func() { _ = rows.Close() }()
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, 0, fmt.Errorf("read pinned Sources: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate pinned Sources: %w", err)
	}
	return ids, revision, nil
}

// SavePins writes a new revision inside the caller's transaction.
func (r *Repository) SavePins(ctx context.Context, ids []uuid.UUID, revision int64) error {
	result, err := r.q.ExecContext(ctx, `UPDATE source_pin_state SET revision = ? WHERE id = 1 AND revision = ?`, revision, revision-1)
	if err != nil {
		return fmt.Errorf("advance pin revision: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read pin revision update: %w", err)
	}
	if changed == 0 {
		return domain.ErrPinsStale.New("Pinned Sources changed. Load the latest pins and edit again.")
	}
	if _, err := r.q.ExecContext(ctx, `DELETE FROM source_pins`); err != nil {
		return fmt.Errorf("clear pin order: %w", err)
	}
	for position, id := range ids {
		if _, err := r.q.ExecContext(ctx, `INSERT INTO source_pins(source_id, position) VALUES (?, ?)`, id.String(), position); err != nil {
			return fmt.Errorf("store pin position: %w", err)
		}
	}
	return nil
}
