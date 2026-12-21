package mcp

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

// Handler exposes Entry MCP tools over Streamable HTTP.
type Handler struct {
	http.Handler
}

type saveLinkInput struct {
	Title       string  `json:"title" jsonschema:"required,Title of the Entry"`
	Link        string  `json:"link" jsonschema:"Optional URL of the Entry"`
	Description string  `json:"description,omitempty" jsonschema:"Optional description"`
	Thumbnail   *string `json:"thumbnail,omitempty" jsonschema:"Optional thumbnail URL"`
	PublishedAt *string `json:"publishedAt,omitempty" jsonschema:"Optional source-published time (RFC3339)"`
}

type saveLinkOutput struct {
	ID      string  `json:"id" jsonschema:"Stable Entry id"`
	Title   string  `json:"title" jsonschema:"Entry title"`
	Link    *string `json:"link" jsonschema:"Optional Entry URL"`
	Created bool    `json:"created" jsonschema:"True when a new Entry was created; false when metadata was refreshed"`
}

type bookmarkLinkInput struct {
	MarkSaved   *bool  `json:"markSaved,omitempty" jsonschema:"Optional; defaults to true. False preserves existing Saved state"`
	Link        string `json:"link" jsonschema:"required,HTTP or HTTPS URL to bookmark"`
	Title       string `json:"title,omitempty" jsonschema:"Optional title. When non-empty, overrides the title fetched from the page"`
	Description string `json:"description,omitempty" jsonschema:"Optional description. When non-empty, overrides the description fetched from the page"`
	SourceID    string `json:"sourceId,omitempty" jsonschema:"Optional active Push Source id. When omitted, the Entry is recorded on Saved links"`
}

type bookmarkLinkOutput struct {
	ID      string `json:"id" jsonschema:"Stable Entry id"`
	Title   string `json:"title" jsonschema:"Entry title"`
	Link    string `json:"link" jsonschema:"Bookmarked URL"`
	Created bool   `json:"created" jsonschema:"True when a new Entry was created; false when an existing Entry was found"`
}

type submitToPushSourceInput struct {
	SourceID    string `json:"sourceId" jsonschema:"required,Destination Push Source id"`
	Title       string `json:"title" jsonschema:"required,Title of the Entry"`
	Link        string `json:"link,omitempty" jsonschema:"Optional URL of the Entry"`
	Description string `json:"description,omitempty" jsonschema:"Optional short description"`
	Body        string `json:"body,omitempty" jsonschema:"Optional Markdown body"`
}

type submitToPushSourceOutput struct {
	Outcome     string  `json:"outcome" jsonschema:"created or already_exists"`
	ID          string  `json:"id" jsonschema:"Stable Entry id"`
	Title       string  `json:"title" jsonschema:"Entry title"`
	Link        *string `json:"link" jsonschema:"Optional Entry URL"`
	Description string  `json:"description" jsonschema:"Short description"`
	Body        string  `json:"body" jsonschema:"Markdown body"`
}

type replaceEntryBodyInput struct {
	EntryID string `json:"entryId" jsonschema:"required,Existing Entry id"`
	Body    string `json:"body" jsonschema:"required,Replacement Markdown body"`
}

type replaceEntryBodyOutput struct {
	ID   string `json:"id" jsonschema:"Stable Entry id"`
	Body string `json:"body" jsonschema:"Revised Markdown body"`
}

// NewServer builds a shared MCP server for my-feed tools.
func NewServer() *mcp.Server {
	return mcp.NewServer(&mcp.Implementation{Name: "my-feed", Version: "v1.0.0"}, nil)
}

// NewStreamableHandler wraps an MCP server as Streamable HTTP.
func NewStreamableHandler(server *mcp.Server) *Handler {
	return &Handler{
		Handler: mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
			return server
		}, &mcp.StreamableHTTPOptions{
			JSONResponse: true,
			Stateless:    true,
		}),
	}
}

// RegisterTools adds Entry-owned MCP tools to server.
func RegisterTools(server *mcp.Server, entries *service.Service) {
	h := &entryTools{svc: entries}
	mcp.AddTool(server, &mcp.Tool{Name: "pick_entries", Description: "Select recent Entries across Sources in fixed round-robin order, without changing reader state."}, h.pickEntries)
	mcp.AddTool(server, &mcp.Tool{Name: "list_source_entry_counts", Description: "Count matching Entries by Source, including Sources with zero matches."}, h.listSourceEntryCounts)
	mcp.AddTool(server, &mcp.Tool{Name: "list_entries", Description: "List Entries with optional Source, unread and Saved filters, sorting and cursor pagination. Defaults to publishedAt descending; use the same filters and sort on continuation."}, h.listEntries)
	mcp.AddTool(server, &mcp.Tool{Name: "get_entry", Description: "Read an Entry by UUID, including its Body and reader state."}, h.getEntry)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "save_link",
		Description: "Record a link as an Entry on the manual Saved links Source. Does not mark the Entry as Saved (bookmarked).",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"title"},
			Properties: map[string]*jsonschema.Schema{
				"title":       {Type: "string", Description: "Title of the Entry"},
				"link":        {Description: "Optional URL of the Entry", AnyOf: []*jsonschema.Schema{{Type: "null"}, {Type: "string"}}},
				"description": {Type: "string", Description: "Optional description"},
				"thumbnail":   {Description: "Optional thumbnail URL", AnyOf: []*jsonschema.Schema{{Type: "null"}, {Type: "string"}}},
				"publishedAt": {Description: "Optional source-published time (RFC3339)", AnyOf: []*jsonschema.Schema{{Type: "null"}, {Type: "string"}}},
			},
		},
	}, h.saveLink)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "bookmark_link",
		Description: "Bookmark an http(s) URL. Fetches the page title, description, and thumbnail, creates an Entry on the manual Saved links Source when the link is new, and marks the Entry Saved by default. Set markSaved to false to leave new Entries unsaved and preserve existing Saved state. Optional title and description override the fetched page metadata. Optional sourceId records a new Entry on an active Push Source instead of Saved links. Fetch failures still record the Entry, using the link as its title unless a title override is supplied. A link owned by another Source stays there without metadata changes. A link already on the target Source is refreshed when the page is fetched.",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"link"},
			Properties: map[string]*jsonschema.Schema{
				"link":        {Type: "string", Description: "HTTP or HTTPS URL to bookmark"},
				"title":       {Type: "string", Description: "Optional title. When non-empty, overrides the title fetched from the page"},
				"description": {Type: "string", Description: "Optional description. When non-empty, overrides the description fetched from the page"},
				"sourceId":    {Type: "string", Description: "Optional active Push Source id. When omitted, the Entry is recorded on Saved links"},
				"markSaved":   {Type: "boolean", Description: "Optional; defaults to true. False preserves existing Saved state"},
			},
		},
	}, h.bookmarkLink)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "submit_to_push_source",
		Description: "Submit an Entry to an active Push Source. Require title and at least body or link. Duplicate non-empty URLs return already_exists without changing the owning Entry.",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"sourceId", "title"},
			Properties: map[string]*jsonschema.Schema{
				"sourceId":    {Type: "string", Description: "Destination Push Source id"},
				"title":       {Type: "string", Description: "Title of the Entry"},
				"link":        {Description: "Optional URL of the Entry", AnyOf: []*jsonschema.Schema{{Type: "null"}, {Type: "string"}}},
				"description": {Type: "string", Description: "Optional short description"},
				"body":        {Type: "string", Description: "Optional Markdown body"},
			},
		},
	}, h.submitToPushSource)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "replace_entry_body",
		Description: "Replace the Markdown body of an existing Entry from any Source. Preserves Entry identity, Source, link, description, recorded time, and read/Saved state.",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"entryId", "body"},
			Properties: map[string]*jsonschema.Schema{
				"entryId": {Type: "string", Description: "Existing Entry id"},
				"body":    {Type: "string", Description: "Replacement Markdown body"},
			},
		},
	}, h.replaceEntryBody)
}

// NewHandler builds a Streamable HTTP MCP handler with Entry tools only.
// Bootstrap should RegisterTools from Source and Entry onto one NewServer instead.
func NewHandler(entries *service.Service) *Handler {
	server := NewServer()
	RegisterTools(server, entries)
	return NewStreamableHandler(server)
}

type entryTools struct {
	svc *service.Service
}

func (h *entryTools) submitToPushSource(ctx context.Context, _ *mcp.CallToolRequest, in submitToPushSourceInput) (*mcp.CallToolResult, submitToPushSourceOutput, error) {
	sourceID, err := uuid.Parse(strings.TrimSpace(in.SourceID))
	if err != nil {
		return nil, submitToPushSourceOutput{}, apperr.InvalidInput.New("sourceId must be a UUID")
	}
	result, err := h.svc.SubmitToPushSource(ctx, service.SubmitToPushSourceInput{
		SourceID:    sourceID,
		Title:       in.Title,
		Link:        in.Link,
		Description: in.Description,
		Body:        in.Body,
	})
	if err != nil {
		return nil, submitToPushSourceOutput{}, err
	}
	var link *string
	if result.Entry.Link != "" {
		link = &result.Entry.Link
	}
	return nil, submitToPushSourceOutput{
		Outcome:     result.Outcome,
		ID:          result.Entry.ID.String(),
		Title:       result.Entry.Title,
		Link:        link,
		Description: result.Entry.Description,
		Body:        result.Entry.Body,
	}, nil
}

func (h *entryTools) replaceEntryBody(ctx context.Context, _ *mcp.CallToolRequest, in replaceEntryBodyInput) (*mcp.CallToolResult, replaceEntryBodyOutput, error) {
	entryID, err := uuid.Parse(strings.TrimSpace(in.EntryID))
	if err != nil {
		return nil, replaceEntryBodyOutput{}, apperr.InvalidInput.New("entryId must be a UUID")
	}
	entry, err := h.svc.ReplaceEntryBody(ctx, service.ReplaceEntryBodyInput{
		EntryID: entryID,
		Body:    in.Body,
	})
	if err != nil {
		return nil, replaceEntryBodyOutput{}, err
	}
	return nil, replaceEntryBodyOutput{
		ID:   entry.ID.String(),
		Body: entry.Body,
	}, nil
}

func (h *entryTools) saveLink(ctx context.Context, _ *mcp.CallToolRequest, in saveLinkInput) (*mcp.CallToolResult, saveLinkOutput, error) {
	var publishedAt *time.Time
	if in.PublishedAt != nil && *in.PublishedAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, *in.PublishedAt)
		if err != nil {
			parsed, err = time.Parse(time.RFC3339, *in.PublishedAt)
			if err != nil {
				return nil, saveLinkOutput{}, apperr.InvalidInput.New("publishedAt must be RFC3339")
			}
		}
		utc := parsed.UTC()
		publishedAt = &utc
	}

	result, err := h.svc.SaveLink(ctx, service.SaveLinkInput{
		Title:       in.Title,
		Link:        in.Link,
		Description: in.Description,
		Thumbnail:   in.Thumbnail,
		PublishedAt: publishedAt,
	})
	if err != nil {
		return nil, saveLinkOutput{}, err
	}
	var link *string
	if result.Entry.Link != "" {
		link = &result.Entry.Link
	}
	return nil, saveLinkOutput{
		ID:      result.Entry.ID.String(),
		Title:   result.Entry.Title,
		Link:    link,
		Created: result.Created,
	}, nil
}

func (h *entryTools) bookmarkLink(ctx context.Context, _ *mcp.CallToolRequest, in bookmarkLinkInput) (*mcp.CallToolResult, bookmarkLinkOutput, error) {
	var sourceID uuid.UUID
	if raw := strings.TrimSpace(in.SourceID); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return nil, bookmarkLinkOutput{}, apperr.InvalidInput.New("sourceId must be a UUID")
		}
		sourceID = parsed
	}
	result, err := h.svc.BookmarkLink(ctx, service.BookmarkLinkInput{
		MarkSaved:   in.MarkSaved,
		SourceID:    sourceID,
		Title:       in.Title,
		Link:        in.Link,
		Description: in.Description,
	})
	if err != nil {
		return nil, bookmarkLinkOutput{}, err
	}
	return nil, bookmarkLinkOutput{
		ID:      result.Entry.ID.String(),
		Title:   result.Entry.Title,
		Link:    result.Entry.Link,
		Created: result.Created,
	}, nil
}
