package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

const (
	minBookmarkTitleRunes       = 3
	maxBookmarkTitleRunes       = 255
	maxBookmarkDescriptionRunes = 1000
)

// PageMetadata is the title, description, thumbnail, and publication time
// read from a remote page for a bookmark.
// Resolved is true when the page was fetched as HTML. False means the fetch
// failed or the response was not HTML, and Title is the fallback link.
type PageMetadata struct {
	Thumbnail   *string
	PublishedAt *time.Time
	Title       string
	Description string
	Resolved    bool
}

// PageMetadataReader fetches bookmark metadata for an http(s) link.
// It returns a validation error when the link is not http or https.
// Fetch failures return Resolved=false and a nil error.
type PageMetadataReader interface {
	Fetch(ctx context.Context, link string) (PageMetadata, error)
}

// NormalizeBookmarkLink trims link and accepts only absolute http(s) URLs.
func NormalizeBookmarkLink(raw string) (string, error) {
	link := strings.TrimSpace(raw)
	parsed, err := url.Parse(link)
	if err != nil || parsed.Hostname() == "" || (!strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https")) {
		return "", apperr.InvalidInput.New("link must be an http or https URL")
	}
	return link, nil
}

// BookmarkLink fetches metadata for a link, records it on the target Source when
// the link is new, and marks the Entry Saved by default. MarkSaved=false preserves Saved state.
// The target is the manual Saved links Source, or an active Push Source when SourceID is set.
// A link owned by another Source stays on that Source. Its metadata is left
// unchanged, and the page is not fetched in that case.
// A link already on the target Source is refreshed when the page is fetched.
// A non-empty Title or Description replaces the fetched value, including when the fetch fails.
// Fetch failures still record the Entry. A new Entry uses the link as its title
// when no title override is supplied. An existing target Entry keeps its metadata when the
// fetch fails and no override is supplied.
func (s *Service) BookmarkLink(ctx context.Context, in BookmarkLinkInput) (*BookmarkLinkResult, error) {
	link, err := NormalizeBookmarkLink(in.Link)
	if err != nil {
		return nil, err
	}
	overrides, err := normalizeBookmarkOverrides(in.Title, in.Description)
	if err != nil {
		return nil, err
	}
	if s.pages == nil {
		return nil, fmt.Errorf("bookmark page metadata reader is not configured")
	}
	markSaved := in.MarkSaved == nil || *in.MarkSaved
	target, err := s.resolveBookmarkSource(ctx, in.SourceID)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.GetEntryByLink(ctx, link)
	if err != nil && !isNotFound(err) {
		return nil, fmt.Errorf("look up entry by link: %w", err)
	}
	if err == nil && existing.SourceID != target.ID {
		saved, err := s.markBookmarked(ctx, existing, markSaved)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}

	meta, err := s.readBookmarkMetadata(ctx, link)
	if err != nil {
		return nil, err
	}
	meta = applyBookmarkOverrides(meta, overrides)
	if existing != nil {
		saved, err := s.refreshBookmarked(ctx, existing, meta, overrides, markSaved)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}

	created, err := s.insertBookmark(ctx, target.ID, link, meta, markSaved)
	if err == nil {
		return &BookmarkLinkResult{Entry: created, Created: true}, nil
	}
	if !isConflict(err) {
		return nil, err
	}

	winner, err := s.repo.GetEntryByLink(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("look up entry by link after conflict: %w", err)
	}
	if winner.SourceID != target.ID {
		saved, err := s.markBookmarked(ctx, winner, markSaved)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}
	saved, err := s.refreshBookmarked(ctx, winner, meta, overrides, markSaved)
	if err != nil {
		return nil, err
	}
	return &BookmarkLinkResult{Entry: saved, Created: false}, nil
}

func (s *Service) resolveBookmarkSource(ctx context.Context, id uuid.UUID) (*sourceapi.SourceRef, error) {
	if id == uuid.Nil {
		manual, err := s.sources.GetManual(ctx)
		if err != nil {
			return nil, fmt.Errorf("load Saved links source: %w", err)
		}
		return manual, nil
	}
	return s.requireActivePushSource(ctx, id)
}

type bookmarkOverrides struct {
	title          string
	description    string
	hasTitle       bool
	hasDescription bool
}

func normalizeBookmarkOverrides(title, description string) (bookmarkOverrides, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title != "" {
		runes := utf8.RuneCountInString(title)
		if runes < minBookmarkTitleRunes || runes > maxBookmarkTitleRunes {
			return bookmarkOverrides{}, apperr.InvalidInput.New("title must be between 3 and 255 characters")
		}
	}
	if utf8.RuneCountInString(description) > maxBookmarkDescriptionRunes {
		return bookmarkOverrides{}, apperr.InvalidInput.New("description must be at most 1000 characters")
	}
	return bookmarkOverrides{
		title:          title,
		description:    description,
		hasTitle:       title != "",
		hasDescription: description != "",
	}, nil
}

func applyBookmarkOverrides(meta PageMetadata, overrides bookmarkOverrides) PageMetadata {
	if overrides.hasTitle {
		meta.Title = overrides.title
	}
	if overrides.hasDescription {
		meta.Description = overrides.description
	}
	return meta
}

func (s *Service) readBookmarkMetadata(ctx context.Context, link string) (PageMetadata, error) {
	meta, err := s.pages.Fetch(ctx, link)
	if err != nil {
		if isInvalidInput(err) {
			return PageMetadata{}, err
		}
		meta = PageMetadata{}
	}
	if !meta.Resolved {
		return PageMetadata{Title: bookmarkTitle("", link)}, nil
	}
	meta.Title = bookmarkTitle(meta.Title, link)
	meta.Description = truncateBookmarkRunes(strings.TrimSpace(meta.Description), maxBookmarkDescriptionRunes)
	meta.Thumbnail = bookmarkThumbnail(meta.Thumbnail)
	return meta, nil
}

func (s *Service) insertBookmark(ctx context.Context, sourceID uuid.UUID, link string, meta PageMetadata, markSaved bool) (*domain.Entry, error) {
	entry, err := domain.NewEntry(sourceID, bookmarkEntryMetadata(link, meta))
	if err != nil {
		return nil, err
	}
	if markSaved {
		entry.MarkSaved(time.Now().UTC())
	}
	created, err := s.repo.CreateEntry(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("create bookmarked entry: %w", err)
	}
	return created, nil
}

func (s *Service) refreshBookmarked(ctx context.Context, entry *domain.Entry, meta PageMetadata, overrides bookmarkOverrides, markSaved bool) (*domain.Entry, error) {
	if meta.Resolved || overrides.hasTitle || overrides.hasDescription {
		md := bookmarkEntryMetadata(entry.Link, meta)
		if !meta.Resolved {
			md.Title = entry.Title
			md.Description = entry.Description
			md.Thumbnail = entry.Thumbnail
			md.PublishedAt = entry.PublishedAt
		}
		if overrides.hasTitle {
			md.Title = overrides.title
		}
		if overrides.hasDescription {
			md.Description = overrides.description
		}
		if err := entry.RefreshMetadata(md); err != nil {
			return nil, err
		}
	}
	if markSaved {
		entry.MarkSaved(time.Now().UTC())
	}
	updated, err := s.repo.UpdateEntry(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("mark bookmarked entry saved: %w", err)
	}
	return updated, nil
}

func (s *Service) markBookmarked(ctx context.Context, entry *domain.Entry, markSaved bool) (*domain.Entry, error) {
	if !markSaved {
		return entry, nil
	}
	entry.MarkSaved(time.Now().UTC())
	updated, err := s.repo.UpdateEntry(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("mark bookmarked entry saved: %w", err)
	}
	return updated, nil
}

func bookmarkEntryMetadata(link string, meta PageMetadata) domain.EntryMetadata {
	return domain.EntryMetadata{
		Title:       meta.Title,
		Link:        link,
		Description: meta.Description,
		Thumbnail:   meta.Thumbnail,
		PublishedAt: meta.PublishedAt,
	}
}

func bookmarkTitle(title, link string) string {
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) < minBookmarkTitleRunes {
		title = strings.TrimSpace(link)
	}
	return truncateBookmarkRunes(title, maxBookmarkTitleRunes)
}

func bookmarkThumbnail(raw *string) *string {
	if raw == nil {
		return nil
	}
	value := strings.TrimSpace(*raw)
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || (!strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https")) {
		return nil
	}
	return &value
}

func truncateBookmarkRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || s == "" || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}

func isInvalidInput(err error) bool {
	var appErr *apperr.AppError
	return errors.As(err, &appErr) && appErr.Kind == apperr.KindInvalid
}
