package http_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"

	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/api"
	"github.com/stretchr/testify/require"
)

func createPushSource(t *testing.T, router http.Handler, name string) source {
	t.Helper()
	return testkit.DecodeSuccess[source](t, testkit.Request(t, router, "POST", "/api/v1/sources/", map[string]any{
		"name": name, "type": "push", "config": map[string]any{},
	}, 201))
}

func TestPushSourceTypesListsPush(t *testing.T) {
	// Arrange
	router := api.New(t)
	listed := testkit.Decode[httpx.SuccessResponse[struct {
		Types []struct {
			Code   string         `json:"code"`
			Label  string         `json:"label"`
			Schema map[string]any `json:"schema"`
		} `json:"types"`
	}]](t, testkit.Request(t, router, "GET", "/api/v1/source-types", nil, 200))

	var push *struct {
		Code   string         `json:"code"`
		Label  string         `json:"label"`
		Schema map[string]any `json:"schema"`
	}
	for i := range listed.Data.Types {
		if listed.Data.Types[i].Code == "push" {
			push = &listed.Data.Types[i]
			break
		}
	}
	require.NotNil(t, push)
	require.Equal(t, "Push", push.Label)
	props, _ := push.Schema["properties"].(map[string]any)
	require.Empty(t, props)
}

func TestCreateMultipleNamedPushSources(t *testing.T) {
	// Arrange
	router := api.New(t)
	daily := createPushSource(t, router, "Daily news")
	releases := createPushSource(t, router, "Release notes")

	require.Equal(t, "push", daily.Type)
	require.Equal(t, "push", releases.Type)
	require.NotEqual(t, daily.ID, releases.ID)
	require.Equal(t, map[string]any{}, daily.Config)
	require.Equal(t, map[string]any{}, releases.Config)
	require.True(t, daily.Active)

	listed := testkit.DecodeSuccess[[]source](t, testkit.Request(t, router, "GET", "/api/v1/sources/?typeEqual=push", nil, 200))
	require.Len(t, listed, 2)
}

func TestRenamingPushSourcePreservesIdentity(t *testing.T) {
	// Arrange
	router := api.New(t)
	created := createPushSource(t, router, "Daily")

	renamed := testkit.DecodeSuccess[source](t, testkit.Request(t, router, "PATCH", "/api/v1/sources/"+created.ID, map[string]any{
		"name": "Daily briefing",
	}, 200))

	require.Equal(t, created.ID, renamed.ID)
	require.Equal(t, "Daily briefing", renamed.Name)
	require.Equal(t, "push", renamed.Type)
	require.Equal(t, created.CreatedAt, renamed.CreatedAt)
}

func TestDeactivateAndReactivatePushSource(t *testing.T) {
	// Arrange
	router := api.New(t)
	created := createPushSource(t, router, "Workflow")
	path := "/api/v1/sources/" + created.ID

	paused := testkit.DecodeSuccess[source](t, testkit.Request(t, router, "POST", path+"/deactivate", nil, 200))
	require.False(t, paused.Active)
	// Act
	require.Equal(t, created.ID, paused.ID)

	resumed := testkit.DecodeSuccess[source](t, testkit.Request(t, router, "POST", path+"/reactivate", nil, 200))
	require.True(t, resumed.Active)
	require.Equal(t, created.ID, resumed.ID)
}

func TestPreviewRejectsPushSource(t *testing.T) {
	// Act
	router := api.New(t)
	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/sources/preview", map[string]any{
		"type": "push", "config": map[string]any{},
	}, 400))
	require.Equal(t, "VALIDATION", failure.Code)
	require.Equal(t, "preview is only available for fetchable sources", failure.Message)
}

func TestPushSourceAllowsProfileImageChange(t *testing.T) {
	// Arrange
	router := api.New(t)
	src := createPushSource(t, router, "Workflow")
	path := "/api/v1/sources/" + src.ID + "/profile-image"
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1)), nil))

	// Act
	upload := httptest.NewRecorder()
	router.ServeHTTP(upload, httptest.NewRequest("PUT", path, bytes.NewReader(buf.Bytes())))
	removed := httptest.NewRecorder()
	router.ServeHTTP(removed, httptest.NewRequest("DELETE", path, nil))

	// Assert
	require.Equal(t, 200, upload.Code, upload.Body.String())
	require.Contains(t, upload.Body.String(), `"profileImageId":"`)
	require.Equal(t, 200, removed.Code, removed.Body.String())
	require.NotContains(t, removed.Body.String(), `"profileImageId":"`)
}

func TestManualSourceRemainsImmutableAlongsidePush(t *testing.T) {
	// Assert
	router := api.New(t)
	createPushSource(t, router, "Workflow")
	sources := testkit.DecodeSuccess[[]source](t, testkit.Request(t, router, "GET", "/api/v1/sources/", nil, 200))
	var manual source
	for _, s := range sources {
		if s.Type == "manual" {
			manual = s
			break
		}
	}
	require.Equal(t, "manual", manual.Type)

	failure := testkit.DecodeFailure(t, testkit.Request(t, router, "POST", "/api/v1/sources/"+manual.ID+"/deactivate", nil, 409))
	require.Equal(t, "MANUAL_SOURCE_IMMUTABLE", failure.Code)
}
