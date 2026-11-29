package http_test

import (
	"net/http/httptest"
	"testing"

	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/larb26656/my-feed/backend/internal/testkit/customtype"
	"github.com/stretchr/testify/require"
)

func TestReaderDiscoversBuiltInSourceTypes(t *testing.T) {
	// Arrange
	router := api.New(t)

	// Act
	page := decodeSuccess[struct {
		Types []struct {
			Code   string         `json:"code"`
			Label  string         `json:"label"`
			Schema map[string]any `json:"schema"`
			UI     map[string]any `json:"ui"`
		} `json:"types"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/source-types", nil, 200))

	// Assert
	require.NotEmpty(t, page.Types)
	found := map[string]bool{}
	for _, typ := range page.Types {
		found[typ.Code] = true
		if typ.Code == "rss" {
			require.NotEmpty(t, typ.Label)
			require.Equal(t, "https://json-schema.org/draft/2020-12/schema", typ.Schema["$schema"])
			require.NotEmpty(t, typ.UI)
		}
	}
	for _, code := range []string{"rss", "youtube", "push"} {
		require.True(t, found[code], "missing type %s", code)
	}
}

func TestExtraSourceTypeDefinitionAppearsInCatalog(t *testing.T) {
	// Arrange
	definition := customtype.Definition(t)
	router := api.NewWithDefinitions(t, t.TempDir(), definition)

	// Act
	page := decodeSuccess[struct {
		Types []struct {
			Code string `json:"code"`
		} `json:"types"`
	}](t, testkit.Request(t, router, "GET", "/api/v1/source-types", nil, 200))

	// Assert
	var foundCustom bool
	for _, typ := range page.Types {
		if typ.Code == "custom" {
			foundCustom = true
			break
		}
	}
	require.True(t, foundCustom)
}

func decodeSuccess[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	result := testkit.Decode[httpx.SuccessResponse[T]](t, response)
	require.True(t, result.Success)
	return result.Data
}
