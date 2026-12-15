package http

import (
	"encoding/json"
	"strings"
	"time"

	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

type saveLinkRequest struct {
	Body        string         `json:"body"`
	Title       string         `json:"title" binding:"required,min=3,max=255"`
	Link        normalizedLink `json:"link" binding:"omitempty,url"`
	Description string         `json:"description" binding:"max=1000"`
	Thumbnail   *string        `json:"thumbnail" binding:"omitempty,url"`
	PublishedAt *time.Time     `json:"publishedAt"`
}

func (req saveLinkRequest) input() service.SaveLinkInput {
	return service.SaveLinkInput{
		Body:        req.Body,
		Title:       req.Title,
		Link:        string(req.Link),
		Description: req.Description,
		Thumbnail:   req.Thumbnail,
		PublishedAt: req.PublishedAt,
	}
}

type bookmarkLinkRequest struct {
	Link normalizedLink `json:"link" binding:"required,url"`
	// Overrides the fetched page title. Omitted or blank uses the fetched title.
	Title trimmedString `json:"title" binding:"omitempty,min=3,max=255"`
	// Overrides the fetched page description. Omitted or blank uses the fetched description.
	Description trimmedString `json:"description" binding:"omitempty,max=1000"`
	// Optional active Push Source id. Omitted uses the Saved links Source.
	SourceID trimmedString `json:"sourceId" binding:"omitempty,uuid"`
}

func (req bookmarkLinkRequest) input() (service.BookmarkLinkInput, error) {
	in := service.BookmarkLinkInput{
		Title:       string(req.Title),
		Link:        string(req.Link),
		Description: string(req.Description),
	}
	if req.SourceID == "" {
		return in, nil
	}
	sourceID, err := uuid.Parse(string(req.SourceID))
	if err != nil {
		return service.BookmarkLinkInput{}, apperr.InvalidInput.New("sourceId must be a UUID")
	}
	in.SourceID = sourceID
	return in, nil
}

type ingestEntryRequest struct {
	SourceID    uuid.UUID  `json:"sourceId" binding:"required"`
	Title       string     `json:"title" binding:"required"`
	Link        string     `json:"link"`
	Description string     `json:"description"`
	Thumbnail   *string    `json:"thumbnail"`
	PublishedAt *time.Time `json:"publishedAt"`
}

func (req ingestEntryRequest) input() service.IngestEntryInput {
	return service.IngestEntryInput{
		SourceID:    req.SourceID,
		Title:       req.Title,
		Link:        req.Link,
		Description: req.Description,
		Thumbnail:   req.Thumbnail,
		PublishedAt: req.PublishedAt,
	}
}

type submitPushEntryRequest struct {
	Thumbnail   *string        `json:"thumbnail" binding:"omitempty,url"`
	PublishedAt *time.Time     `json:"publishedAt"`
	SourceID    uuid.UUID      `json:"sourceId" binding:"required"`
	Title       string         `json:"title" binding:"required,min=1,max=255"`
	Link        normalizedLink `json:"link" binding:"omitempty,url"`
	Description string         `json:"description" binding:"max=1000"`
	Body        string         `json:"body"`
}

func (req submitPushEntryRequest) input() service.SubmitToPushSourceInput {
	return service.SubmitToPushSourceInput{
		Thumbnail:   req.Thumbnail,
		PublishedAt: req.PublishedAt,
		SourceID:    req.SourceID,
		Title:       req.Title,
		Link:        string(req.Link),
		Description: req.Description,
		Body:        req.Body,
	}
}

type replaceEntryBodyRequest struct {
	Body string `json:"body"`
}

func (req replaceEntryBodyRequest) input(entryID uuid.UUID) service.ReplaceEntryBodyInput {
	return service.ReplaceEntryBodyInput{EntryID: entryID, Body: req.Body}
}

type listFeedQuery struct {
	httpx.CursorPageOption
	Mode string `form:"mode" binding:"oneof=balanced newest oldest"`
}

func (req listFeedQuery) input() service.ListFeedInput {
	return service.ListFeedInput{Mode: req.Mode, PageSize: req.PageSize, Cursor: req.Cursor}
}

type listEntriesQuery struct {
	httpx.CursorPageOption
	SourceID        *queryUUID           `form:"sourceId"`
	SourceType      string               `form:"sourceType"`
	Unread          bool                 `form:"unread"`
	SavedOnly       bool                 `form:"savedOnly"`
	CreatedAtSort   sortoption.Direction `form:"createdAtSort"`
	PublishedAtSort sortoption.Direction `form:"publishedAtSort"`
	SavedAtSort     sortoption.Direction `form:"savedAtSort"`
}

type queryUUID struct {
	uuid.UUID
}

func (id *queryUUID) UnmarshalParam(value string) error {
	return id.UnmarshalText([]byte(value))
}

func (req listEntriesQuery) input() service.ListEntriesInput {
	in := service.ListEntriesInput{PageSize: &req.PageSize}
	in.Criteria.Unread = req.Unread
	in.Criteria.SavedOnly = req.SavedOnly
	in.Sort.CreatedAtSort = req.CreatedAtSort
	in.Sort.PublishedAtSort = req.PublishedAtSort
	in.Sort.SavedAtSort = req.SavedAtSort
	if req.SourceID != nil {
		in.Criteria.SourceID = &req.SourceID.UUID
	}
	if req.SourceType != "" {
		sourceType := req.SourceType
		in.Criteria.SourceType = &sourceType
	}
	if req.Cursor != "" {
		in.Cursor = &req.Cursor
	}
	return in
}

type normalizedLink string

func (l *normalizedLink) UnmarshalJSON(data []byte) error {
	trimmed, err := trimJSONString(data)
	if err != nil || trimmed == nil {
		return err
	}
	*l = normalizedLink(*trimmed)
	return nil
}

type trimmedString string

func (s *trimmedString) UnmarshalJSON(data []byte) error {
	trimmed, err := trimJSONString(data)
	if err != nil || trimmed == nil {
		return err
	}
	*s = trimmedString(*trimmed)
	return nil
}

func trimJSONString(data []byte) (*string, error) {
	if string(data) == "null" {
		return nil, nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(value)
	return &trimmed, nil
}
