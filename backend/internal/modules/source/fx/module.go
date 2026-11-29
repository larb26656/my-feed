// Package fx declares Source composition providers for Uber Fx.
//
// Domain, service, repository, and adapter packages stay Fx-free; only this
// composition package imports go.uber.org/fx.
package fx

import (
	"context"

	"go.uber.org/fx"

	fileapi "github.com/larb26656/my-feed/backend/internal/modules/file/api"
	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/source/repository"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	typeapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	"github.com/larb26656/my-feed/backend/internal/platform/database"
)

// Module provides Source persistence and API bindings without mounting HTTP or
// starting workers. Concrete *sourcesvc.Service stays private; peers resolve
// sourceapi.EntryReader (and Reader) instead.
var Module = fx.Module("source",
	fx.Provide(
		provideNilPreparer,
		provideNilObtainer,
		provideNilStorage,
	),
	fx.Provide(
		fx.Annotate(provideRepository, fx.As(new(repository.Repository))),
		sourcesvc.New,
		fx.Private,
	),
	fx.Provide(
		fx.Annotate(bindEntryReader, fx.As(new(sourceapi.EntryReader))),
		fx.Annotate(bindReader, fx.As(new(sourceapi.Reader))),
	),
	fx.Invoke(ensureSavedLinks),
)

func provideRepository(pool *database.Pool) *sourcesqlite.Repository {
	return sourcesqlite.NewRepository(pool)
}

func provideNilPreparer() typeapi.Preparer { return nil }
func provideNilObtainer() typeapi.Obtainer { return nil }
func provideNilStorage() fileapi.Storage   { return nil }

func bindEntryReader(s *sourcesvc.Service) sourceapi.EntryReader { return s }
func bindReader(s *sourcesvc.Service) sourceapi.Reader           { return s }

func ensureSavedLinks(s *sourcesvc.Service) error {
	_, err := s.EnsureSavedLinks(context.Background())
	return err
}
