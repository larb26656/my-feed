package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	fetchapimocks "github.com/larb26656/my-feed/backend/internal/modules/fetch/api/mocks"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourceapimocks "github.com/larb26656/my-feed/backend/internal/modules/source/api/mocks"
	sourcelifecycle "github.com/larb26656/my-feed/backend/internal/modules/sourcelifecycle/service"
	databasemocks "github.com/larb26656/my-feed/backend/internal/platform/database/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDeactivateSourceUpdatesSourceAndPendingFetchJobInOneTransaction(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	sourceID := uuid.New()
	deactivated := &sourceapi.Source{ID: sourceID, Active: false}

	db := databasemocks.NewMockTransactor(ctrl)
	source := sourceapimocks.NewMockLifecycle(ctrl)
	fetch := fetchapimocks.NewMockSourceLifecycle(ctrl)

	db.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		},
	)
	gomock.InOrder(
		source.EXPECT().DeactivateSource(gomock.Any(), sourceID).Return(deactivated, nil),
		fetch.EXPECT().HandleSourceDeactivated(gomock.Any(), sourceID).Return(nil),
	)

	got, err := sourcelifecycle.New(db, source, fetch).DeactivateSource(ctx, sourceID)

	require.NoError(t, err)
	require.Equal(t, deactivated, got)
}

func TestDeactivateSourcePropagatesFetchJobFailureThroughTransaction(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	sourceID := uuid.New()
	deactivated := &sourceapi.Source{ID: sourceID, Active: false}
	failure := errors.New("fetch job update failed")

	db := databasemocks.NewMockTransactor(ctrl)
	source := sourceapimocks.NewMockLifecycle(ctrl)
	fetch := fetchapimocks.NewMockSourceLifecycle(ctrl)

	db.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		},
	)
	gomock.InOrder(
		source.EXPECT().DeactivateSource(gomock.Any(), sourceID).Return(deactivated, nil),
		fetch.EXPECT().HandleSourceDeactivated(gomock.Any(), sourceID).Return(failure),
	)

	got, err := sourcelifecycle.New(db, source, fetch).DeactivateSource(ctx, sourceID)

	require.ErrorIs(t, err, failure)
	require.Nil(t, got)
}
