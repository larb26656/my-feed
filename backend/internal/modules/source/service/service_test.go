package service_test

import (
	"context"
	"errors"
	"testing"

	sourcesqlite "github.com/larb26656/my-feed/backend/internal/modules/source/adapter/sqlite"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/source/repository"
	sourcerepomocks "github.com/larb26656/my-feed/backend/internal/modules/source/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestEnsuringSavedLinksRepeatedlyKeepsOneSystemSource(t *testing.T) {
	// Arrange
	pool := testkit.NewDatabase(t)
	svc := service.New(sourcesqlite.NewRepository(pool), nil, nil, nil)
	first, err := svc.EnsureSavedLinks(context.Background())
	require.NoError(t, err)

	// Act: ensure the same source again and inspect the stored result.
	second, err := svc.EnsureSavedLinks(context.Background())
	require.NoError(t, err)
	sources, err := svc.ListSources(context.Background(), service.ListSourcesInput{})

	// Assert
	require.NoError(t, err)
	require.Equal(t, first, second)
	require.Len(t, sources, 1)
	require.Equal(t, domain.TypeManual, sources[0].Type)
	require.Equal(t, "Saved links", sources[0].Name)
}

func TestEnsuringSavedLinksUsesTheSourceCreatedByAnotherWriter(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := sourcerepomocks.NewMockRepository(ctrl)
	winner, err := domain.NewManualSource(domain.SavedLinksName)
	require.NoError(t, err)
	gomock.InOrder(
		repo.EXPECT().GetManualSource(gomock.Any()).Return(nil, apperr.ResourceNotFound.New("source not found")),
		repo.EXPECT().CreateSource(gomock.Any(), gomock.Any()).Return(apperr.ResourceConflict.New("another writer won")),
		repo.EXPECT().GetManualSource(gomock.Any()).Return(winner, nil),
	)

	// Act: ensure the system source.
	got, err := service.New(repo, nil, nil, nil).EnsureSavedLinks(context.Background())

	// Assert
	require.NoError(t, err)
	require.Equal(t, winner, got)
}

func TestEnsuringSavedLinksPropagatesStorageFailures(t *testing.T) {
	// Arrange
	failure := errors.New("storage unavailable")
	for _, stage := range []string{"lookup", "create", "lookup after conflict"} {
		t.Run(stage, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := sourcerepomocks.NewMockRepository(ctrl)
			switch stage {
			case "lookup":
				repo.EXPECT().GetManualSource(gomock.Any()).Return(nil, failure)
			case "create":
				gomock.InOrder(
					repo.EXPECT().GetManualSource(gomock.Any()).Return(nil, apperr.ResourceNotFound.New("source not found")),
					repo.EXPECT().CreateSource(gomock.Any(), gomock.Any()).Return(failure),
				)
			case "lookup after conflict":
				gomock.InOrder(
					repo.EXPECT().GetManualSource(gomock.Any()).Return(nil, apperr.ResourceNotFound.New("source not found")),
					repo.EXPECT().CreateSource(gomock.Any(), gomock.Any()).Return(apperr.ResourceConflict.New("another writer won")),
					repo.EXPECT().GetManualSource(gomock.Any()).Return(nil, failure),
				)
			}

			// Act: ensure the system source.
			got, err := service.New(repo, nil, nil, nil).EnsureSavedLinks(context.Background())

			// Assert
			require.ErrorIs(t, err, failure)
			require.Nil(t, got)
		})
	}
}

func TestListSourcesPageRejectsInvalidSortWithoutHTTP(t *testing.T) {
	svc := service.New(nil, nil, nil, nil)
	_, _, err := svc.ListSourcesPage(context.Background(), service.ListSourcesPageInput{
		Page: repository.SourcePage{Page: 1, PageSize: 10},
		Sort: repository.SourceListSort{TypeSort: "sideways"},
	})
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperr.KindInvalid, appErr.Kind)
}
