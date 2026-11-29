package push

import (
	"context"

	"github.com/google/uuid"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
)

// Definition registers the fixed Push Source Type without Obtain.
func Definition() typeapi.Definition {
	return typeapi.Definition{
		Code:  "push",
		Label: "Push",
		Schema: map[string]any{
			"$schema":              "https://json-schema.org/draft/2020-12/schema",
			"type":                 "object",
			"additionalProperties": false,
			"properties":           map[string]any{},
		},
		FieldOrder: nil,
		UI:         map[string]any{},
		Normalize:  normalize,
	}
}

func normalize(_ context.Context, _ map[string]any) (map[string]any, string, error) {
	return map[string]any{}, uuid.NewString(), nil
}
