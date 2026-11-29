package fxtest_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	fileapi "github.com/larb26656/my-feed/backend/internal/modules/file/api"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

type stubStorage struct{ replaced bool }

func (s *stubStorage) Save(context.Context, []byte) (string, error) { return "", nil }
func (s *stubStorage) Read(context.Context, string) ([]byte, error) { return nil, nil }
func (s *stubStorage) Delete(context.Context, string) error         { return nil }

func TestReplaceSwapsFileStorageWithoutRewiringModules(t *testing.T) {
	// Arrange
	fake := &stubStorage{replaced: true}
	var got fileapi.Storage

	app := fxtest.NewApp(t,
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		sourcefx.EnsureSavedLinks,
		entryfx.Module,
		entryfx.HTTP,
		fx.Replace(fx.Annotate(fake, fx.As(new(fileapi.Storage)))),
		fx.Populate(&got),
	)

	// Act
	saved := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](t, testkit.Request(t, app.Engine(), "POST", "/api/v1/entries/save-link", map[string]string{
		"title": "Via replace",
		"link":  "https://example.test/replaced",
	}, 201))

	// Assert
	require.Equal(t, fake, got)
	require.NotEmpty(t, saved.ID)
}
