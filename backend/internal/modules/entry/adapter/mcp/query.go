package mcp

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	sortoption "github.com/larb26656/my-feed/backend/internal/platform/sort"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listEntriesInput struct {
	SourceID        string `json:"sourceId,omitempty" jsonschema:"Filter by Source UUID"`
	Unread          bool   `json:"unread,omitempty" jsonschema:"Only unread Entries"`
	SavedOnly       bool   `json:"savedOnly,omitempty" jsonschema:"Only Saved Entries"`
	CreatedAtSort   string `json:"createdAtSort,omitempty" jsonschema:"Recorded time direction: asc or desc"`
	PublishedAtSort string `json:"publishedAtSort,omitempty" jsonschema:"Published time direction: asc or desc"`
	SavedAtSort     string `json:"savedAtSort,omitempty" jsonschema:"Saved time direction: asc or desc"`
	PageSize        *int   `json:"pageSize,omitempty" jsonschema:"Page size from 1 to 100; defaults to 10"`
	Cursor          string `json:"cursor,omitempty" jsonschema:"Continuation cursor; retain the same filters and sort"`
}

type entryOutput struct {
	ID          string     `json:"id"`
	SourceID    string     `json:"sourceId"`
	Title       string     `json:"title"`
	Link        *string    `json:"link"`
	Description string     `json:"description"`
	Body        *string    `json:"body"`
	Thumbnail   *string    `json:"thumbnail,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	ReadAt      *time.Time `json:"readAt,omitempty"`
	SavedAt     *time.Time `json:"savedAt,omitempty"`
}
type listEntriesOutput struct {
	Entries    []entryOutput `json:"entries"`
	PageSize   int           `json:"pageSize"`
	NextCursor *string       `json:"nextCursor,omitempty"`
	Watermark  *int64        `json:"watermark,omitempty"`
}
type getEntryInput struct {
	EntryID string `json:"entryId" jsonschema:"required,Entry UUID"`
}

func entryToOutput(e *domain.Entry) entryOutput {
	var link, body *string
	if e.Link != "" {
		link = &e.Link
	}
	if e.Body != "" {
		body = &e.Body
	}
	return entryOutput{ID: e.ID.String(), SourceID: e.SourceID.String(), Title: e.Title, Link: link, Description: e.Description, Body: body, Thumbnail: e.Thumbnail, PublishedAt: e.PublishedAt, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt, ReadAt: e.ReadAt, SavedAt: e.SavedAt}
}

func (h *entryTools) listEntries(ctx context.Context, _ *mcp.CallToolRequest, in listEntriesInput) (*mcp.CallToolResult, listEntriesOutput, error) {
	size := 10
	if in.PageSize != nil {
		size = *in.PageSize
	}
	if size < 1 || size > 100 {
		return nil, listEntriesOutput{}, apperr.InvalidInput.New("pageSize must be between 1 and 100")
	}
	input := service.ListEntriesInput{PageSize: &size}
	if in.SourceID != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.SourceID))
		if err != nil {
			return nil, listEntriesOutput{}, apperr.InvalidInput.New("sourceId must be a UUID")
		}
		input.Criteria.SourceID = &id
	}
	input.Criteria.Unread = in.Unread
	input.Criteria.SavedOnly = in.SavedOnly
	input.Sort.CreatedAtSort = sortoption.Direction(in.CreatedAtSort)
	input.Sort.PublishedAtSort = sortoption.Direction(in.PublishedAtSort)
	input.Sort.SavedAtSort = sortoption.Direction(in.SavedAtSort)
	if in.Cursor != "" {
		input.Cursor = &in.Cursor
	}
	result, err := h.svc.ListEntries(ctx, input)
	if err != nil {
		return nil, listEntriesOutput{}, err
	}
	out := listEntriesOutput{Entries: make([]entryOutput, 0, len(result.Entries)), PageSize: size, NextCursor: result.NextCursor, Watermark: result.Watermark}
	for _, entry := range result.Entries {
		out.Entries = append(out.Entries, entryToOutput(entry))
	}
	return nil, out, nil
}

func (h *entryTools) getEntry(ctx context.Context, _ *mcp.CallToolRequest, in getEntryInput) (*mcp.CallToolResult, entryOutput, error) {
	id, err := uuid.Parse(strings.TrimSpace(in.EntryID))
	if err != nil {
		return nil, entryOutput{}, apperr.InvalidInput.New("entryId must be a UUID")
	}
	entry, err := h.svc.GetEntry(ctx, id)
	if err != nil {
		return nil, entryOutput{}, err
	}
	return nil, entryToOutput(entry), nil
}
