package http_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

func TestSavingALinkViaFxHarnessAssignsTheSystemManualSource(t *testing.T) {
	// Arrange — Source + Entry (+ file/type ports); Saved Links seed; no fetch.
	app := fxtest.NewApp(t,
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		entryfx.HTTP,
	)

	// Act
	saved := testkit.DecodeSuccess[entry](t, testkit.Request(t, app.Engine(), "POST", "/api/v1/entries/save-link", map[string]string{
		"title":       "Bookmark",
		"link":        "https://example.test/article",
		"publishedAt": "2025-01-02T10:04:05.123+07:00",
	}, 201))

	// Assert
	require.NotEmpty(t, saved.ID)
	require.NotEmpty(t, saved.SourceID)
	require.Equal(t, "Bookmark", saved.Title)
	require.Equal(t, "https://example.test/article", saved.Link)
	require.NotNil(t, saved.PublishedAt)
	require.Equal(t, "2025-01-02T03:04:05.123Z", *saved.PublishedAt)
}
