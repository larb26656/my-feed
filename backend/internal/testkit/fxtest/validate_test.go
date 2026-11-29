package fxtest_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	entryfx "github.com/larb26656/my-feed/backend/internal/modules/entry/fx"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcefx "github.com/larb26656/my-feed/backend/internal/modules/source/fx"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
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
	// PoC options are only Source + Entry (+ HTTP). Fetch is absent by construction.
	require.NoError(t, fx.ValidateApp(
		fxtest.ValidationPlatform(),
		sourcefx.Module,
		entryfx.Module,
		entryfx.HTTP,
	))
}
