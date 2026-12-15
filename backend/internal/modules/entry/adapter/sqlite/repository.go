package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"

	"github.com/google/uuid"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

type Repository struct{ q database.Executor }

func NewRepository(db database.Executor) *Repository { return &Repository{q: db} }

const entryColumns = `id, source_id, title, link, description, body, thumbnail, published_at, created_at, updated_at, read_at, saved_at`

func (r *Repository) CreateEntry(ctx context.Context, e *domain.Entry) (*domain.Entry, error) {
	row := r.q.QueryRowContext(ctx, `INSERT INTO entries (`+entryColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING `+entryColumns,
		e.ID.String(), e.SourceID.String(), e.Title, linkArg(e.Link), e.Description, bodyArg(e.Body), e.Thumbnail,
		timeArg(e.PublishedAt), e.CreatedAt.UTC().UnixNano(), e.UpdatedAt.UTC().UnixNano(), timeArg(e.ReadAt), timeArg(e.SavedAt))
	created, err := scanEntry(row)
	if database.IsUniqueConstraintViolation(err) {
		return nil, apperr.ResourceConflict.New("entry already exists for source and link")
	}
	return created, err
}

func (r *Repository) CreateEntryForActivePush(ctx context.Context, e *domain.Entry) (*domain.Entry, error) {
	row := r.q.QueryRowContext(ctx, `INSERT INTO entries (`+entryColumns+`)
SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
FROM sources
WHERE id = ? AND type = 'push' AND active = 1
RETURNING `+entryColumns,
		e.ID.String(), e.SourceID.String(), e.Title, linkArg(e.Link), e.Description, bodyArg(e.Body), e.Thumbnail,
		timeArg(e.PublishedAt), e.CreatedAt.UTC().UnixNano(), e.UpdatedAt.UTC().UnixNano(), timeArg(e.ReadAt), timeArg(e.SavedAt),
		e.SourceID.String())
	created, err := scanEntry(row)
	if err == nil {
		return created, nil
	}
	var appErr *apperr.AppError
	if errors.As(err, &appErr) && appErr.Code == apperr.ResourceNotFound.Code {
		return nil, domain.ErrSourceDeactivated.New("cannot submit to a deactivated Push Source")
	}
	if database.IsUniqueConstraintViolation(err) {
		return nil, apperr.ResourceConflict.New("entry already exists for source and link")
	}
	return nil, err
}

func (r *Repository) GetEntryByID(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return scanEntry(r.q.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = ?`, id.String()))
}

func (r *Repository) GetEntryByLink(ctx context.Context, link string) (*domain.Entry, error) {
	return scanEntry(r.q.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM entries WHERE link = ?`, link))
}

func entrySelectList(qualify bool) string {
	if !qualify {
		return entryColumns
	}
	parts := strings.Split(entryColumns, ", ")
	for i, part := range parts {
		parts[i] = "entries." + part
	}
	return strings.Join(parts, ", ")
}

func (r *Repository) ListEntries(ctx context.Context, after *repository.EntryListCursor, criteria repository.EntryListCriteria, sort repository.EntryListSort, limit int) ([]*domain.Entry, error) {
	qualify := criteria.SourceType != nil
	col := func(name string) string {
		if qualify {
			return "entries." + name
		}
		return name
	}
	query := `SELECT ` + entrySelectList(qualify) + ` FROM entries WHERE 1=1`
	args := []any{}
	if criteria.SourceType != nil {
		query = `SELECT ` + entrySelectList(true) + ` FROM entries INNER JOIN sources ON sources.id = entries.source_id WHERE sources.type = ?`
		args = append(args, *criteria.SourceType)
	}
	if criteria.SourceID != nil {
		query += ` AND ` + col("source_id") + ` = ?`
		args = append(args, criteria.SourceID.String())
	}
	if criteria.SavedOnly {
		query += ` AND ` + col("saved_at") + ` IS NOT NULL`
	}
	if criteria.Unread {
		query += ` AND ` + col("read_at") + ` IS NULL`
	}
	type sortField struct {
		column    string
		direction sortoption.Direction
		value     *time.Time
	}
	fields := []sortField{{col("created_at"), sort.CreatedAtSort, nil}, {col("published_at"), sort.PublishedAtSort, nil}, {col("saved_at"), sort.SavedAtSort, nil}}
	if after != nil {
		fields[0].value = &after.CreatedAt
		fields[1].value = after.PublishedAt
		fields[2].value = after.SavedAt
	}
	var orders, alternatives, equal []string
	var seekArgs, equalArgs []any
	for _, field := range fields {
		if field.direction == "" {
			continue
		}
		direction, op := "ASC", ">"
		if field.direction == sortoption.Desc {
			direction, op = "DESC", "<"
		}
		orders = append(orders, field.column+" IS NULL ASC", field.column+" "+direction)
		if after == nil {
			continue
		}
		var comparison string
		var comparisonArgs []any
		if field.value == nil {
			comparison = "0"
			equal = append(equal, field.column+" IS NULL")
		} else {
			value := field.value.UTC().UnixNano()
			comparison = "(" + field.column + " IS NULL OR " + field.column + " " + op + " ?)"
			comparisonArgs = append(comparisonArgs, value)
			equal = append(equal, field.column+" = ?")
		}
		prefix := equal[:len(equal)-1]
		alternatives = append(alternatives, "("+strings.Join(append(append([]string{}, prefix...), comparison), " AND ")+")")
		seekArgs = append(seekArgs, equalArgs...)
		seekArgs = append(seekArgs, comparisonArgs...)
		if field.value != nil {
			equalArgs = append(equalArgs, field.value.UTC().UnixNano())
		}
	}
	orders = append(orders, col("id")+" ASC")
	if after != nil {
		alternatives = append(alternatives, "("+strings.Join(append(equal, col("id")+" > ?"), " AND ")+")")
		seekArgs = append(seekArgs, equalArgs...)
		seekArgs = append(seekArgs, after.ID.String())
		query += " AND (" + strings.Join(alternatives, " OR ") + ")"
		args = append(args, seekArgs...)
	}
	query += " ORDER BY " + strings.Join(orders, ", ") + " LIMIT ?"
	args = append(args, limit)
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]*domain.Entry, 0, limit)
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) CountSavedEntries(ctx context.Context) (int, error) {
	var count int
	err := r.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE saved_at IS NOT NULL`).Scan(&count)
	return count, err
}

func (r *Repository) UpdateEntry(ctx context.Context, e *domain.Entry) (*domain.Entry, error) {
	row := r.q.QueryRowContext(ctx, `UPDATE entries SET title = ?, link = ?, description = ?, body = ?, thumbnail = ?, published_at = ?, updated_at = ?, read_at = ?, saved_at = ? WHERE id = ? RETURNING `+entryColumns,
		e.Title, linkArg(e.Link), e.Description, bodyArg(e.Body), e.Thumbnail, timeArg(e.PublishedAt), e.UpdatedAt.UTC().UnixNano(), timeArg(e.ReadAt), timeArg(e.SavedAt), e.ID.String())
	return scanEntry(row)
}

type scanner interface{ Scan(...any) error }

func scanEntry(row scanner) (*domain.Entry, error) {
	var e domain.Entry
	var id, sourceID string
	var link, body, thumbnail sql.NullString
	var publishedAt, readAt, savedAt sql.NullInt64
	var createdAt, updatedAt int64
	err := row.Scan(&id, &sourceID, &e.Title, &link, &e.Description, &body, &thumbnail, &publishedAt, &createdAt, &updatedAt, &readAt, &savedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.ResourceNotFound.Wrap(err, "entry not found")
		}
		return nil, err
	}
	var parseErr error
	if e.ID, parseErr = uuid.Parse(id); parseErr != nil {
		return nil, parseErr
	}
	if e.SourceID, parseErr = uuid.Parse(sourceID); parseErr != nil {
		return nil, parseErr
	}
	e.Link = link.String
	e.Body = body.String
	if thumbnail.Valid {
		e.Thumbnail = &thumbnail.String
	}
	e.PublishedAt = nullableTime(publishedAt)
	e.ReadAt = nullableTime(readAt)
	e.SavedAt = nullableTime(savedAt)
	e.CreatedAt = time.Unix(0, createdAt).UTC()
	e.UpdatedAt = time.Unix(0, updatedAt).UTC()
	return &e, nil
}

func timeArg(v *time.Time) any {
	if v == nil {
		return nil
	}
	return v.UTC().UnixNano()
}

func nullableTime(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.Unix(0, v.Int64).UTC()
	return &t
}

func linkArg(link string) any {
	if link == "" {
		return nil
	}
	return link
}

func (r *Repository) CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error) {
	var count int
	err := r.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE source_id = ?`, sourceID.String()).Scan(&count)
	return count, err
}

func (r *Repository) DeleteEntry(ctx context.Context, id uuid.UUID) error {
	result, err := r.q.ExecContext(ctx, `DELETE FROM entries WHERE id = ?`, id.String())
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return apperr.ResourceNotFound.New("entry not found")
	}
	return nil
}

func (r *Repository) DeleteForSource(ctx context.Context, id uuid.UUID) error {
	_, err := r.q.ExecContext(ctx, `DELETE FROM entries WHERE source_id = ?`, id.String())
	return err
}

func bodyArg(body string) any {
	if body == "" {
		return nil
	}
	return body
}

// Changing these ranking parameters requires a new balanced cursor version.
const (
	recentWindow  = 48 * time.Hour
	rankingWindow = 6 * time.Hour
	penalty       = 15 * time.Minute
	maxPenalty    = 2 * time.Hour
)

func (r *Repository) ListBalanced(ctx context.Context, initial time.Time, after *repository.BalancedFeedCursor, limit int) ([]repository.BalancedRow, error) {
	query := `WITH eligible AS (SELECT *, COALESCE(published_at, created_at) AS sort_at FROM entries WHERE created_at <= ?),
 recent AS (SELECT *, ROW_NUMBER() OVER (PARTITION BY source_id, sort_at / ? ORDER BY sort_at DESC, id ASC) AS source_rank FROM eligible WHERE sort_at >= ?),
 ordered AS (SELECT *, 0 AS feed_group, sort_at - MIN(MIN(source_rank - 1, ? / ? + 1) * ?, ?) AS score FROM recent UNION ALL SELECT *, 0 AS source_rank, 1 AS feed_group, sort_at AS score FROM eligible WHERE sort_at < ?)
 SELECT ` + entryColumns + `, feed_group, score, sort_at FROM ordered`
	args := []any{initial.UnixNano(), int64(rankingWindow), initial.Add(-recentWindow).UnixNano(), int64(maxPenalty), int64(penalty), int64(penalty), int64(maxPenalty), initial.Add(-recentWindow).UnixNano()}
	if after != nil {
		query += ` WHERE feed_group > ? OR (feed_group = ? AND (score < ? OR (score = ? AND (sort_at < ? OR (sort_at = ? AND id > ?)))))`
		args = append(args, after.Group, after.Group, after.Score, after.Score, after.SortAt.UnixNano(), after.SortAt.UnixNano(), after.ID.String())
	}
	query += ` ORDER BY feed_group ASC, score DESC, sort_at DESC, id ASC LIMIT ?`
	args = append(args, limit)
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]repository.BalancedRow, 0, limit)
	for rows.Next() {
		var group int
		var score, sortAt int64
		e, err := scanEntry(balancedScanner{rows, &group, &score, &sortAt})
		if err != nil {
			return nil, err
		}
		out = append(out, repository.BalancedRow{Entry: e, Position: repository.BalancedFeedCursor{Initial: initial, Group: group, Score: score, SortAt: time.Unix(0, sortAt).UTC(), ID: e.ID}})
	}
	return out, rows.Err()
}

type balancedScanner struct {
	rows          *sql.Rows
	group         *int
	score, sortAt *int64
}

func (s balancedScanner) Scan(dest ...any) error {
	return s.rows.Scan(append(dest, s.group, s.score, s.sortAt)...)
}
