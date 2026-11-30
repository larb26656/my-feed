package http

import (
	"time"

	"github.com/google/uuid"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

type sourceResponse struct {
	Config         map[string]any `json:"config"`
	ProfileImageID *string        `json:"profileImageId" extensions:"x-nullable"`
	ID             uuid.UUID      `json:"id"`
	Name           string         `json:"name"`
	Type           string         `json:"type"`
	Active         bool           `json:"active"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

func toSourceResponse(s *domain.Source) sourceResponse {
	resp := sourceResponse{ID: s.ID, Name: s.Name, Type: string(s.Type), Active: s.Active, CreatedAt: s.CreatedAt.UTC(), UpdatedAt: s.UpdatedAt.UTC()}
	resp.Config = s.Config
	resp.ProfileImageID = optionalString(s.ProfileImageID)
	return resp
}

func toLifecycleResponse(s *sourceapi.Source) sourceResponse {
	return sourceResponse{
		Config:         s.Config,
		ProfileImageID: optionalString(s.ProfileImageID),
		ID:             s.ID,
		Name:           s.Name,
		Type:           string(s.Type),
		Active:         s.Active,
		CreatedAt:      s.CreatedAt.UTC(),
		UpdatedAt:      s.UpdatedAt.UTC(),
	}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// PageResponse describes the list envelope emitted by httpx.Page.
type PageResponse struct {
	Success bool             `json:"success"`
	Data    []sourceResponse `json:"data"`
	Meta    httpx.PageMeta   `json:"meta"`
}

type (
	previewResponse struct {
		Entry *previewEntryResponse `json:"entry" extensions:"x-nullable"`
	}
	previewEntryResponse struct {
		Title       string     `json:"title" binding:"required"`
		Link        string     `json:"link" binding:"required"`
		Description string     `json:"description,omitempty"`
		Thumbnail   *string    `json:"thumbnail,omitempty"`
		PublishedAt *time.Time `json:"publishedAt,omitempty"`
	}
)

func toPreviewResponse(e *sourceapi.PreviewEntry) previewResponse {
	if e == nil {
		return previewResponse{}
	}
	return previewResponse{Entry: &previewEntryResponse{Title: e.Title, Link: e.Link, Description: e.Description, Thumbnail: e.Thumbnail, PublishedAt: e.PublishedAt}}
}

type deletionPreviewResponse struct {
	EntryCount int `json:"entryCount"`
}

type pinsResponse struct {
	Sources  []sourceResponse `json:"sources"`
	Revision int64            `json:"revision"`
}
