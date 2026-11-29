package mcp

import (
	"context"
	"net/http"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
)

// ActivePushLister lists active Push Sources for MCP discovery.
type ActivePushLister interface {
	ListActivePush(ctx context.Context) ([]sourceapi.SourceRef, error)
}

type listPushSourcesInput struct{}

type pushSourceOutput struct {
	ID   string `json:"id" jsonschema:"Stable Push Source id"`
	Name string `json:"name" jsonschema:"Push Source display name"`
}

type listPushSourcesOutput struct {
	Sources []pushSourceOutput `json:"sources" jsonschema:"Active Push Sources"`
}

// NewStreamableHandler wraps an MCP server as Streamable HTTP.
func NewStreamableHandler(server *mcp.Server) http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		JSONResponse: true,
		Stateless:    true,
	})
}

// RegisterTools adds Source-owned MCP tools to server.
func RegisterTools(server *mcp.Server, sources ActivePushLister) {
	h := &handler{sources: sources}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_push_sources",
		Description: "List active Push Sources by name and ID. Deactivated Push Sources are excluded.",
		InputSchema: &jsonschema.Schema{
			Type:       "object",
			Properties: map[string]*jsonschema.Schema{},
		},
	}, h.listPushSources)
}

type handler struct {
	sources ActivePushLister
}

func (h *handler) listPushSources(ctx context.Context, _ *mcp.CallToolRequest, _ listPushSourcesInput) (*mcp.CallToolResult, listPushSourcesOutput, error) {
	refs, err := h.sources.ListActivePush(ctx)
	if err != nil {
		return nil, listPushSourcesOutput{}, err
	}
	out := listPushSourcesOutput{Sources: make([]pushSourceOutput, 0, len(refs))}
	for _, ref := range refs {
		out.Sources = append(out.Sources, pushSourceOutput{ID: ref.ID.String(), Name: ref.Name})
	}
	return nil, out, nil
}
