package mcp

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type selectionInput struct {
	Start      string   `json:"start" jsonschema:"required,Inclusive RFC3339 start with timezone"`
	End        string   `json:"end" jsonschema:"required,Exclusive RFC3339 end with timezone"`
	SourceIDs  []string `json:"sourceIds,omitempty" jsonschema:"Optional nonempty Source UUID list"`
	UnreadOnly bool     `json:"unreadOnly,omitempty" jsonschema:"Only unread Entries"`
}
type pickInput struct {
	selectionInput
	Count int `json:"count" jsonschema:"required,Number of Entries from 1 to 100"`
}
type countInput struct {
	selectionInput
	PageSize *int   `json:"pageSize,omitempty" jsonschema:"Page size from 1 to 100; defaults to 20"`
	Cursor   string `json:"cursor,omitempty" jsonschema:"Continuation cursor"`
}
type sourceCount struct {
	SourceID string `json:"sourceId"`
	Name     string `json:"name,omitempty"`
	Count    int    `json:"count"`
}
type pickOutput struct {
	Entries        []entryOutput `json:"entries"`
	RequestedCount int           `json:"requestedCount"`
	ReturnedCount  int           `json:"returnedCount"`
	SourceCounts   []sourceCount `json:"sourceCounts"`
}
type countsOutput struct {
	Sources    []sourceCount `json:"sources"`
	NextCursor *string       `json:"nextCursor,omitempty"`
}

func (in selectionInput) parse() (service.SelectionInput, error) {
	start, err := time.Parse(time.RFC3339Nano, in.Start)
	if err != nil {
		return service.SelectionInput{}, apperr.InvalidInput.New("start must be RFC3339 with timezone")
	}
	end, err := time.Parse(time.RFC3339Nano, in.End)
	if err != nil {
		return service.SelectionInput{}, apperr.InvalidInput.New("end must be RFC3339 with timezone")
	}
	result := service.SelectionInput{Start: start, End: end, UnreadOnly: in.UnreadOnly}
	if in.SourceIDs != nil {
		result.SourceIDs = make([]uuid.UUID, 0, len(in.SourceIDs))
		for _, v := range in.SourceIDs {
			id, err := uuid.Parse(v)
			if err != nil {
				return result, apperr.InvalidInput.New("sourceIds must contain valid UUIDs")
			}
			result.SourceIDs = append(result.SourceIDs, id)
		}
	}
	return result, nil
}

func (h *entryTools) pickEntries(ctx context.Context, _ *mcp.CallToolRequest, in pickInput) (*mcp.CallToolResult, pickOutput, error) {
	f, err := in.selectionInput.parse()
	if err != nil {
		return nil, pickOutput{}, err
	}
	entries, err := h.svc.PickEntries(ctx, f, in.Count)
	if err != nil {
		return nil, pickOutput{}, err
	}
	out := pickOutput{Entries: make([]entryOutput, 0, len(entries)), RequestedCount: in.Count, ReturnedCount: len(entries), SourceCounts: []sourceCount{}}
	positions := map[string]int{}
	for _, e := range entries {
		out.Entries = append(out.Entries, entryToOutput(e))
		id := e.SourceID.String()
		i, ok := positions[id]
		if !ok {
			i = len(out.SourceCounts)
			positions[id] = i
			out.SourceCounts = append(out.SourceCounts, sourceCount{SourceID: id})
		}
		out.SourceCounts[i].Count++
	}
	return nil, out, nil
}

func (h *entryTools) listSourceEntryCounts(ctx context.Context, _ *mcp.CallToolRequest, in countInput) (*mcp.CallToolResult, countsOutput, error) {
	f, err := in.selectionInput.parse()
	if err != nil {
		return nil, countsOutput{}, err
	}
	size := 20
	if in.PageSize != nil {
		size = *in.PageSize
	}
	result, err := h.svc.ListSourceEntryCounts(ctx, f, size, in.Cursor)
	if err != nil {
		return nil, countsOutput{}, err
	}
	out := countsOutput{Sources: make([]sourceCount, 0, len(result.Sources)), NextCursor: result.NextCursor}
	for _, s := range result.Sources {
		out.Sources = append(out.Sources, sourceCount{SourceID: s.SourceID.String(), Name: s.Name, Count: s.Count})
	}
	return nil, out, nil
}
