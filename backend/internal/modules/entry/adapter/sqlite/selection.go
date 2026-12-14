package sqlite

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
)

func selectionCriteria(f repository.SelectionFilter) (string, []any) {
	query := `COALESCE(e.published_at, e.created_at) >= ? AND COALESCE(e.published_at, e.created_at) < ?`
	args := []any{f.Start.UnixNano(), f.End.UnixNano()}
	if f.UnreadOnly {
		query += ` AND e.read_at IS NULL`
	}
	if f.SourceIDs != nil {
		placeholders := make([]string, len(f.SourceIDs))
		for i, id := range f.SourceIDs {
			placeholders[i] = "?"
			args = append(args, id.String())
		}
		query += ` AND e.source_id IN (` + strings.Join(placeholders, ",") + `)`
	}
	return query, args
}

func (r *Repository) PickEntries(ctx context.Context, f repository.SelectionFilter, limit int) ([]*domain.Entry, error) {
	where, args := selectionCriteria(f)
	query := `WITH eligible AS (SELECT e.*, COALESCE(e.published_at,e.created_at) AS sort_at FROM entries e WHERE ` + where + `), ranked AS (SELECT *, ROW_NUMBER() OVER (PARTITION BY source_id ORDER BY sort_at DESC,id ASC) AS round, MAX(sort_at) OVER (PARTITION BY source_id) AS newest FROM eligible) SELECT ` + entryColumns + ` FROM ranked ORDER BY round ASC,newest DESC,source_id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]*domain.Entry, 0, limit)
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *Repository) ListSourceEntryCounts(ctx context.Context, f repository.SelectionFilter, after string, limit int) ([]repository.SourceEntryCount, error) {
	where, args := selectionCriteria(f)
	query := `SELECT s.id,s.name,COUNT(e.id) FROM sources s LEFT JOIN entries e ON e.source_id=s.id AND ` + where + ` WHERE s.id > ?`
	args = append(args, after)
	if f.SourceIDs != nil {
		placeholders := make([]string, len(f.SourceIDs))
		for i, id := range f.SourceIDs {
			placeholders[i] = "?"
			args = append(args, id.String())
		}
		query += ` AND s.id IN (` + strings.Join(placeholders, ",") + `)`
	}
	query += ` GROUP BY s.id,s.name ORDER BY s.id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make([]repository.SourceEntryCount, 0, limit)
	for rows.Next() {
		var id string
		var c repository.SourceEntryCount
		if err := rows.Scan(&id, &c.Name, &c.Count); err != nil {
			return nil, err
		}
		c.SourceID, err = uuid.Parse(id)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
