package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"

	"github.com/google/uuid"

	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/repository"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/platform/cursor"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

type Service struct {
	repo    repository.Repository
	sources sourceapi.EntryReader
	pages   PageMetadataReader
	tx      database.Transactor
}

func New(repo repository.Repository, sources sourceapi.EntryReader, tx database.Transactor) *Service {
	return &Service{repo: repo, sources: sources, tx: tx}
}

// SetPageMetadata configures bookmark page fetches. Bootstrap passes a reader
// backed by an SSRF-guarded HTTP client.
func (s *Service) SetPageMetadata(reader PageMetadataReader) {
	s.pages = reader
}

var _ entryapi.Deletion = (*Service)(nil)

// SaveLink records an Entry on the system manual "Saved links" Source.
// The client does not pass a Source id; the server resolves the singleton.
func (s *Service) SaveLink(ctx context.Context, in SaveLinkInput) (*SaveLinkResult, error) {
	src, err := s.sources.GetManual(ctx)
	if err != nil {
		return nil, err
	}
	result, err := s.upsertEntry(ctx, src.ID, entryMeta(in))
	if err != nil {
		return nil, err
	}
	return &SaveLinkResult{Entry: result.Entry, Created: result.Created}, nil
}

// IngestEntry records an Entry into an active fetchable Source.
// Rejects non-fetchable (manual, push), missing, and deactivated Sources.
func (s *Service) IngestEntry(ctx context.Context, in IngestEntryInput) (*IngestEntryResult, error) {
	src, err := s.sources.Get(ctx, in.SourceID)
	if err != nil {
		return nil, err
	}
	if !src.Type.IsFetchable() {
		return nil, apperr.InvalidInput.New("ingest can only record Entries into fetchable Sources")
	}
	if !src.Active {
		return nil, domain.ErrSourceDeactivated.New("cannot ingest into a deactivated source")
	}
	return s.upsertEntry(ctx, src.ID, entryMeta{
		Title:       in.Title,
		Link:        in.Link,
		Description: in.Description,
		Thumbnail:   in.Thumbnail,
		PublishedAt: in.PublishedAt,
	})
}

// SubmitToPushSource records an Entry on an active Push Source.
// Require at least Body or Link. Linkless submissions always create a new Entry.
// An existing URL returns already_exists with the owning Entry and does not refresh metadata or Source.
func (s *Service) SubmitToPushSource(ctx context.Context, in SubmitToPushSourceInput) (*SubmitToPushSourceResult, error) {
	src, err := s.requireActivePushSource(ctx, in.SourceID)
	if err != nil {
		return nil, err
	}
	link := strings.TrimSpace(in.Link)
	body := strings.TrimSpace(in.Body)
	if link == "" && body == "" {
		return nil, apperr.InvalidInput.New("body or link is required")
	}
	meta := domain.EntryMetadata{
		Title:       in.Title,
		Link:        link,
		Description: in.Description,
		Body:        body,
		Thumbnail:   in.Thumbnail,
		PublishedAt: in.PublishedAt,
	}
	entry, err := domain.NewEntry(src.ID, meta)
	if err != nil {
		return nil, err
	}

	if link != "" {
		existing, err := s.repo.GetEntryByLink(ctx, link)
		if err == nil {
			return &SubmitToPushSourceResult{Entry: existing, Outcome: SubmitOutcomeAlreadyExists}, nil
		}
		if !isNotFound(err) {
			return nil, err
		}
	}

	// Atomic insert: only writes when the destination is still an active Push Source.
	created, err := s.repo.CreateEntryForActivePush(ctx, entry)
	if err == nil {
		return &SubmitToPushSourceResult{Entry: created, Outcome: SubmitOutcomeCreated}, nil
	}
	if isInactivePushDestination(err) {
		if _, checkErr := s.requireActivePushSource(ctx, in.SourceID); checkErr != nil {
			return nil, checkErr
		}
		return nil, err
	}
	if link == "" || !isConflict(err) {
		return nil, err
	}
	existing, err := s.repo.GetEntryByLink(ctx, link)
	if err != nil {
		return nil, err
	}
	return &SubmitToPushSourceResult{Entry: existing, Outcome: SubmitOutcomeAlreadyExists}, nil
}

func isInactivePushDestination(err error) bool {
	var appErr *apperr.AppError
	return errors.As(err, &appErr) && appErr.Code == domain.ErrSourceDeactivated.Code
}

func (s *Service) requireActivePushSource(ctx context.Context, id uuid.UUID) (*sourceapi.SourceRef, error) {
	src, err := s.sources.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := src.AcceptsPushSubmission(); err != nil {
		return nil, err
	}
	return src, nil
}

type entryMeta struct {
	Body        string
	Title       string
	Link        string
	Description string
	Thumbnail   *string
	PublishedAt *time.Time
}

func (s *Service) upsertEntry(ctx context.Context, sourceID uuid.UUID, in entryMeta) (*IngestEntryResult, error) {
	meta := domain.EntryMetadata{
		Body:        in.Body,
		Title:       in.Title,
		Link:        in.Link,
		Description: in.Description,
		Thumbnail:   in.Thumbnail,
		PublishedAt: in.PublishedAt,
	}

	entry, err := domain.NewEntry(sourceID, meta)
	if err != nil {
		return nil, err
	}
	link := strings.TrimSpace(in.Link)
	if link == "" {
		created, err := s.repo.CreateEntry(ctx, entry)
		if err != nil {
			return nil, err
		}
		return &IngestEntryResult{Entry: created, Created: true}, nil
	}
	existing, err := s.repo.GetEntryByLink(ctx, link)
	if err == nil {
		if existing.SourceID != sourceID {
			return &IngestEntryResult{Entry: existing, Created: false}, nil
		}
		if err := existing.RefreshMetadata(meta); err != nil {
			return nil, err
		}
		updated, err := s.repo.UpdateEntry(ctx, existing)
		if err != nil {
			return nil, err
		}
		return &IngestEntryResult{Entry: updated, Created: false}, nil
	}
	if !isNotFound(err) {
		return nil, err
	}

	created, err := s.repo.CreateEntry(ctx, entry)
	if err == nil {
		return &IngestEntryResult{Entry: created, Created: true}, nil
	}
	if !isConflict(err) {
		return nil, err
	}

	// Race: another writer inserted the same link first.
	existing, err = s.repo.GetEntryByLink(ctx, entry.Link)
	if err != nil {
		return nil, err
	}
	if existing.SourceID != sourceID {
		return &IngestEntryResult{Entry: existing, Created: false}, nil
	}
	if err := existing.RefreshMetadata(meta); err != nil {
		return nil, err
	}
	updated, err := s.repo.UpdateEntry(ctx, existing)
	if err != nil {
		return nil, err
	}
	return &IngestEntryResult{Entry: updated, Created: false}, nil
}

func (s *Service) DeleteEntry(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteEntry(ctx, id)
}

func (s *Service) GetEntry(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return s.repo.GetEntryByID(ctx, id)
}

// ReplaceEntryBody replaces the Markdown body of an Entry from any Source.
// Identity, Source, link, description, recorded time, and read/Saved state are preserved.
func (s *Service) ReplaceEntryBody(ctx context.Context, in ReplaceEntryBodyInput) (*domain.Entry, error) {
	return s.updateEntry(ctx, in.EntryID, func(e *domain.Entry) {
		e.ReplaceBody(in.Body)
	})
}

const DefaultEntryPageSize = 20

func (s *Service) ListEntries(ctx context.Context, in ListEntriesInput) (*ListEntriesResult, error) {
	if in.Criteria.SourceID == nil || in.Cursor != nil {
		return s.listEntries(ctx, in, "")
	}
	sourceID := *in.Criteria.SourceID
	var (
		result   *ListEntriesResult
		boundary int64
	)
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		boundary, err = s.repo.SnapshotBoundary(ctx, sourceID)
		if err != nil {
			return fmt.Errorf("read Source Feed snapshot boundary: %w", err)
		}
		result, err = s.listEntries(ctx, in, "")
		return err
	})
	if err != nil {
		return nil, err
	}
	result.Watermark = &boundary
	return result, nil
}

func (s *Service) listEntries(ctx context.Context, in ListEntriesInput, feedMode string) (*ListEntriesResult, error) {
	if in.Criteria.SourceType != nil && !sourceapi.SourceType(*in.Criteria.SourceType).Known() {
		return nil, apperr.InvalidInput.New("invalid source type")
	}
	sort := &in.Sort
	if *sort == (repository.EntryListSort{}) {
		sort.PublishedAtSort = sortoption.Desc
	}
	for _, direction := range []sortoption.Direction{sort.CreatedAtSort, sort.PublishedAtSort, sort.SavedAtSort} {
		if direction != "" && !direction.Valid() {
			return nil, apperr.InvalidInput.New("invalid sort direction")
		}
	}
	pageSize := DefaultEntryPageSize
	if in.PageSize != nil && *in.PageSize >= 1 {
		pageSize = *in.PageSize
	}

	var after *repository.EntryListCursor
	if in.Cursor != nil {
		decoded, err := decodeEntryCursor(*in.Cursor, in.Criteria, in.Sort, feedMode)
		if err != nil {
			return nil, err
		}
		after = decoded
	}

	rows, err := s.repo.ListEntries(ctx, after, in.Criteria, in.Sort, pageSize+1)
	if err != nil {
		return nil, err
	}

	result := &ListEntriesResult{Entries: rows}
	if len(rows) > pageSize {
		result.Entries = rows[:pageSize]
		last := result.Entries[pageSize-1]
		nextCursor, err := encodeEntryCursor(last, in.Criteria, in.Sort, feedMode)
		if err != nil {
			return nil, fmt.Errorf("encode Entry cursor: %w", err)
		}
		result.NextCursor = &nextCursor
	}
	return result, nil
}

func (s *Service) CountSavedEntries(ctx context.Context) (int, error) {
	return s.repo.CountSavedEntries(ctx)
}

type entryCursorCriteria struct {
	repository.EntryListCriteria
	Sort repository.EntryListSort `json:"sort"`
}

type entryCursorPayload struct {
	Version  int                        `json:"version"`
	FeedMode string                     `json:"feedMode,omitempty"`
	Position repository.EntryListCursor `json:"position"`
	Criteria entryCursorCriteria        `json:"criteria"`
}

func encodeEntryCursor(entry *domain.Entry, criteria repository.EntryListCriteria, sort repository.EntryListSort, feedMode string) (string, error) {
	return cursor.Encode(entryCursorPayload{Version: 1, FeedMode: feedMode, Position: repository.EntryListCursor{CreatedAt: entry.CreatedAt, PublishedAt: entry.PublishedAt, SavedAt: entry.SavedAt, ID: entry.ID}, Criteria: entryCursorCriteria{EntryListCriteria: criteria, Sort: sort}})
}

func decodeEntryCursor(token string, criteria repository.EntryListCriteria, sort repository.EntryListSort, feedMode string) (*repository.EntryListCursor, error) {
	var payload entryCursorPayload
	if err := cursor.Decode(token, &payload); err != nil || payload.Version != 1 || payload.FeedMode != feedMode || payload.Position.CreatedAt.IsZero() || payload.Position.ID == uuid.Nil {
		return nil, apperr.InvalidInput.New("invalid cursor")
	}
	stored := payload.Criteria
	if stored.Sort != sort || (stored.SourceID == nil) != (criteria.SourceID == nil) || (stored.SourceID != nil && *stored.SourceID != *criteria.SourceID) || (stored.SourceType == nil) != (criteria.SourceType == nil) || (stored.SourceType != nil && *stored.SourceType != *criteria.SourceType) || stored.Unread != criteria.Unread || stored.SavedOnly != criteria.SavedOnly {
		return nil, apperr.InvalidInput.New("cursor does not match criteria")
	}
	return &payload.Position, nil
}

func (s *Service) MarkEntryRead(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return s.updateEntry(ctx, id, func(e *domain.Entry) {
		e.MarkRead(time.Now().UTC())
	})
}

func (s *Service) ClearEntryRead(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return s.updateEntry(ctx, id, (*domain.Entry).ClearRead)
}

func (s *Service) MarkEntrySaved(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return s.updateEntry(ctx, id, func(e *domain.Entry) {
		e.MarkSaved(time.Now().UTC())
	})
}

func (s *Service) ClearEntrySaved(ctx context.Context, id uuid.UUID) (*domain.Entry, error) {
	return s.updateEntry(ctx, id, (*domain.Entry).ClearSaved)
}

func (s *Service) updateEntry(ctx context.Context, id uuid.UUID, mutate func(*domain.Entry)) (*domain.Entry, error) {
	entry, err := s.repo.GetEntryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	mutate(entry)
	return s.repo.UpdateEntry(ctx, entry)
}

func isNotFound(err error) bool {
	var ae *apperr.AppError
	return errors.As(err, &ae) && ae.Kind == apperr.KindNotFound
}

func isConflict(err error) bool {
	var ae *apperr.AppError
	return errors.As(err, &ae) && ae.Code == apperr.ResourceConflict.Code
}

func (s *Service) ListFeed(ctx context.Context, in ListFeedInput) (*ListEntriesResult, error) {
	if in.PageSize < 1 || in.PageSize > 100 {
		return nil, apperr.InvalidInput.New("invalid page size")
	}
	switch in.Mode {
	case "balanced":
		return s.listBalanced(ctx, in)
	case "newest", "oldest":
		input := ListEntriesInput{PageSize: &in.PageSize}
		input.Sort.PublishedAtSort = sortoption.Desc
		if in.Mode == "oldest" {
			input.Sort.PublishedAtSort = sortoption.Asc
		}
		if in.Cursor != "" {
			input.Cursor = &in.Cursor
		}
		return s.listEntries(ctx, input, in.Mode)
	default:
		return nil, apperr.InvalidInput.New("invalid feed mode")
	}
}

type balancedCursorPayload struct {
	Version  int                           `json:"version"`
	Mode     string                        `json:"mode"`
	Position repository.BalancedFeedCursor `json:"position"`
}

func encodeBalancedCursor(position repository.BalancedFeedCursor) (string, error) {
	return cursor.Encode(balancedCursorPayload{Version: 2, Mode: "balanced", Position: position})
}

func decodeBalancedCursor(token string) (*repository.BalancedFeedCursor, error) {
	var payload balancedCursorPayload
	var fields struct {
		Position struct {
			Score *int64 `json:"score"`
		} `json:"position"`
	}
	if err := cursor.Decode(token, &payload); err != nil || cursor.Decode(token, &fields) != nil || fields.Position.Score == nil || payload.Version != 2 || payload.Mode != "balanced" {
		return nil, apperr.InvalidInput.New("Invalid Feed cursor")
	}
	p := payload.Position
	if p.Initial.IsZero() || p.SortAt.IsZero() || p.ID == uuid.Nil || p.Group < 0 || p.Group > 1 || p.Score > p.SortAt.UnixNano() || (p.Group == 1 && p.Score != p.SortAt.UnixNano()) {
		return nil, apperr.InvalidInput.New("Invalid Feed cursor")
	}
	return &p, nil
}

func (s *Service) listBalanced(ctx context.Context, in ListFeedInput) (*ListEntriesResult, error) {
	initial := time.Now().UTC()
	var after *repository.BalancedFeedCursor
	if in.Cursor != "" {
		decoded, err := decodeBalancedCursor(in.Cursor)
		if err != nil {
			return nil, err
		}
		initial = decoded.Initial
		after = decoded
	}
	rows, err := s.repo.ListBalanced(ctx, initial, after, in.PageSize+1)
	if err != nil {
		return nil, fmt.Errorf("list balanced feed: %w", err)
	}
	result := &ListEntriesResult{Entries: make([]*domain.Entry, 0, in.PageSize)}
	if len(rows) > in.PageSize {
		nextCursor, err := encodeBalancedCursor(rows[in.PageSize-1].Position)
		if err != nil {
			return nil, fmt.Errorf("encode balanced feed cursor: %w", err)
		}
		result.NextCursor = &nextCursor
		rows = rows[:in.PageSize]
	}
	for _, row := range rows {
		result.Entries = append(result.Entries, row.Entry)
	}
	return result, nil
}

func (s *Service) CountForSourceDeletion(ctx context.Context, sourceID uuid.UUID) (int, error) {
	return s.repo.CountForSourceDeletion(ctx, sourceID)
}

func (s *Service) DeleteForSource(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteForSource(ctx, id)
}
