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

// Handler exposes Entry recording tools over Streamable HTTP MCP.
type Handler struct {
	http.Handler
	svc *service.Service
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

type listPushSourcesInput struct{}

type pushSourceOutput struct {
	ID   string `json:"id" jsonschema:"Stable Push Source id"`
	Name string `json:"name" jsonschema:"Push Source display name"`
}

type listPushSourcesOutput struct {
	Sources []pushSourceOutput `json:"sources" jsonschema:"Active Push Sources"`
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

// NewHandler builds a Streamable HTTP MCP handler with Entry tools.
func NewHandler(entries *service.Service) *Handler {
	h := &Handler{svc: entries}
	server := mcp.NewServer(&mcp.Implementation{Name: "my-feed", Version: "v1.0.0"}, nil)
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
		Name:        "list_push_sources",
		Description: "List active Push Sources by name and ID. Deactivated Push Sources are excluded.",
		InputSchema: &jsonschema.Schema{
			Type:       "object",
			Properties: map[string]*jsonschema.Schema{},
		},
	}, h.listPushSources)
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
	h.Handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		JSONResponse: true,
		Stateless:    true,
	})
	return h
}

func (h *Handler) listPushSources(ctx context.Context, _ *mcp.CallToolRequest, _ listPushSourcesInput) (*mcp.CallToolResult, listPushSourcesOutput, error) {
	refs, err := h.svc.ListActivePushSources(ctx)
	if err != nil {
		return nil, listPushSourcesOutput{}, err
	}
	out := listPushSourcesOutput{Sources: make([]pushSourceOutput, 0, len(refs))}
	for _, ref := range refs {
		out.Sources = append(out.Sources, pushSourceOutput{ID: ref.ID.String(), Name: ref.Name})
	}
	return nil, out, nil
}

func (h *Handler) submitToPushSource(ctx context.Context, _ *mcp.CallToolRequest, in submitToPushSourceInput) (*mcp.CallToolResult, submitToPushSourceOutput, error) {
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

func (h *Handler) replaceEntryBody(ctx context.Context, _ *mcp.CallToolRequest, in replaceEntryBodyInput) (*mcp.CallToolResult, replaceEntryBodyOutput, error) {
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

func (h *Handler) saveLink(ctx context.Context, _ *mcp.CallToolRequest, in saveLinkInput) (*mcp.CallToolResult, saveLinkOutput, error) {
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
