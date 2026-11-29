package fxtest_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	filefx "github.com/larb26656/my-feed/backend/internal/modules/file/fx"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	sourcetypefx "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/fx"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/larb26656/my-feed/backend/internal/testkit/fxtest"
)

func TestPoCGraphValidates(t *testing.T) {
	err := fx.ValidateApp(fxtest.PoCGraph()...)
	require.NoError(t, err)
}

func TestPoCGraphExposesEntryReaderNotConcreteSourceService(t *testing.T) {
	require.NoError(t, fx.ValidateApp(append(fxtest.PoCGraph(),
		fx.Invoke(func(sourceapi.EntryReader) {}),
	)...))

	err := fx.ValidateApp(append(fxtest.PoCGraph(),
		fx.Invoke(func(*sourcesvc.Service) {}),
	)...)
	require.Error(t, err)
}

func TestPoCGraphDoesNotRequireFetch(t *testing.T) {
	// PoC options are Source + Entry (+ file/type ports, HTTP). Fetch is absent by construction.
	require.NoError(t, fx.ValidateApp(
		fxtest.ValidationPlatform(),
		filefx.Module,
		sourcetypefx.Module,
		sourcefx.Module,
		entryfx.Module,
		entryfx.HTTP,
	))
}

func TestSourcetypeExportsCatalogNotConcreteRegistry(t *testing.T) {
	require.NoError(t, fx.ValidateApp(append(fxtest.PoCGraph(),
		fx.Invoke(func(typeapi.Catalog) {}),
	)...))

	err := fx.ValidateApp(append(fxtest.PoCGraph(),
		fx.Invoke(func(*typesvc.Registry) {}),
	)...)
	require.Error(t, err)
}
