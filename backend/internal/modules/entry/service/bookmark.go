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

// BookmarkLink fetches metadata for a link, records it on the manual Saved links
// Source when the link is new, and marks the Entry Saved.
// A link owned by another Source stays on that Source. Its metadata is left
// unchanged and the Entry is marked Saved. The page is not fetched in that case.
// A link already on Saved links is refreshed when the page is fetched, then marked Saved.
// Fetch failures still create or mark the Entry Saved, using the link as the title
// when a new Entry is written and leaving existing Saved links metadata unchanged.
func (s *Service) BookmarkLink(ctx context.Context, in BookmarkLinkInput) (*BookmarkLinkResult, error) {
	link, err := NormalizeBookmarkLink(in.Link)
	if err != nil {
		return nil, err
	}
	if s.pages == nil {
		return nil, fmt.Errorf("bookmark page metadata reader is not configured")
	}
	manual, err := s.sources.GetManual(ctx)
	if err != nil {
		return nil, fmt.Errorf("load Saved links source: %w", err)
	}

	existing, err := s.repo.GetEntryByLink(ctx, link)
	if err != nil && !isNotFound(err) {
		return nil, fmt.Errorf("look up entry by link: %w", err)
	}
	if err == nil && existing.SourceID != manual.ID {
		saved, err := s.markBookmarked(ctx, existing)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}

	meta, err := s.readBookmarkMetadata(ctx, link)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		saved, err := s.refreshBookmarked(ctx, existing, meta)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}

	created, err := s.insertBookmark(ctx, manual.ID, link, meta)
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
	if winner.SourceID != manual.ID {
		saved, err := s.markBookmarked(ctx, winner)
		if err != nil {
			return nil, err
		}
		return &BookmarkLinkResult{Entry: saved, Created: false}, nil
	}
	saved, err := s.refreshBookmarked(ctx, winner, meta)
	if err != nil {
		return nil, err
	}
	return &BookmarkLinkResult{Entry: saved, Created: false}, nil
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

func (s *Service) insertBookmark(ctx context.Context, sourceID uuid.UUID, link string, meta PageMetadata) (*domain.Entry, error) {
	entry, err := domain.NewEntry(sourceID, bookmarkEntryMetadata(link, meta))
	if err != nil {
		return nil, err
	}
	entry.MarkSaved(time.Now().UTC())
	created, err := s.repo.CreateEntry(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("create bookmarked entry: %w", err)
	}
	return created, nil
}

func (s *Service) refreshBookmarked(ctx context.Context, entry *domain.Entry, meta PageMetadata) (*domain.Entry, error) {
	if meta.Resolved {
		if err := entry.RefreshMetadata(bookmarkEntryMetadata(entry.Link, meta)); err != nil {
			return nil, err
		}
	}
	return s.markBookmarked(ctx, entry)
}

func (s *Service) markBookmarked(ctx context.Context, entry *domain.Entry) (*domain.Entry, error) {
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
