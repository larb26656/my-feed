package service_test

import (
	"context"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	api "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/stretchr/testify/require"
)

func TestStartupRejectsInvalidSourceTypeDefinitions(t *testing.T) {
	// Arrange
	invalid := rss.Definition(nil)
	invalid.UI["url"] = map[string]any{"label": "URL", "widget": "unsupported"}
	_, err := service.New(invalid)
	require.Error(t, err)
}

func TestStartupRejectsWidgetTypeMismatch(t *testing.T) {
	// Arrange
	definition := rss.Definition(nil)
	definition.UI["url"] = map[string]any{"label": "URL", "widget": "checkbox"}
	_, err := service.New(definition)
	require.Error(t, err)
}

func TestStartupAllowsMissingObtainHandler(t *testing.T) {
	// Arrange
	definition := rss.Definition(nil)
	definition.Obtainer = nil
	_, err := service.New(definition)
	require.NoError(t, err)
}

func TestStartupAllowsEmptyConfigSchemaWithoutObtain(t *testing.T) {
	// Arrange
	definition := api.Definition{
		Code: "push", Label: "Push",
		Schema: map[string]any{
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type":    "object", "additionalProperties": false,
			"properties": map[string]any{},
		},
		FieldOrder: nil,
		UI:         map[string]any{},
		Normalize: func(_ context.Context, config map[string]any) (map[string]any, string, error) {
			return config, "key", nil
		},
	}
	registry, err := service.New(definition)
	// Act
	require.NoError(t, err)
	config, key, err := registry.Prepare(t.Context(), "push", map[string]any{})
	require.NoError(t, err)
	require.Equal(t, map[string]any{}, config)
	require.Equal(t, "key", key)
}

func TestStartupRejectsInvalidFieldOrder(t *testing.T) {
	// Act
	for _, order := range [][]string{nil, {"missing"}, {"url", "url"}} {
		definition := rss.Definition(nil)
		definition.FieldOrder = order
		_, err := service.New(definition)
		require.ErrorContains(t, err, "field order")
	}
}
