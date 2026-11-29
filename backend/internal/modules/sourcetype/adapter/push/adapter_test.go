package push_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/push"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/stretchr/testify/require"
)

func TestDefinitionRegistersWithoutObtain(t *testing.T) {
	// Arrange
	registry, err := service.New(push.Definition())
	require.NoError(t, err)
	defs := registry.Definitions()
	require.Len(t, defs, 1)
	require.Equal(t, "push", defs[0].Code)
	require.Equal(t, "Push", defs[0].Label)
	require.Nil(t, defs[0].Obtainer)
}

func TestPrepareEmitsUniqueKeyPerCall(t *testing.T) {
	// Arrange
	registry, err := service.New(push.Definition())
	require.NoError(t, err)

	firstConfig, firstKey, err := registry.Prepare(t.Context(), "push", map[string]any{})
	require.NoError(t, err)
	secondConfig, secondKey, err := registry.Prepare(t.Context(), "push", map[string]any{})
	require.NoError(t, err)

	require.Equal(t, map[string]any{}, firstConfig)
	require.Equal(t, map[string]any{}, secondConfig)
	_, err = uuid.Parse(firstKey)
	require.NoError(t, err)
	_, err = uuid.Parse(secondKey)
	require.NoError(t, err)
	require.NotEqual(t, firstKey, secondKey)
}

func TestPrepareRejectsUnknownProperties(t *testing.T) {
	// Arrange
	registry, err := service.New(push.Definition())
	require.NoError(t, err)

	_, _, err = registry.Prepare(t.Context(), "push", map[string]any{"url": "https://example.test"})
	require.Error(t, err)
}
