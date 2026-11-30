package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	repomocks "github.com/larb26656/my-feed/backend/internal/modules/source/repository/mocks"
	"github.com/larb26656/my-feed/backend/internal/modules/source/service"
	txmocks "github.com/larb26656/my-feed/backend/internal/platform/database/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPinFailurePreservesItsCauseAndDoesNotReturnASuccessfulCollection(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repo := repomocks.NewMockRepository(ctrl)
	tx := txmocks.NewMockTransactor(ctrl)
	src, err := domain.NewManualSource(domain.SavedLinksName)
	require.NoError(t, err)
	failure := errors.New("pin storage failed")
	tx.EXPECT().WithinTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
	repo.EXPECT().GetSourceByID(gomock.Any(), src.ID).Return(src, nil)
	repo.EXPECT().GetPins(gomock.Any()).Return([]uuid.UUID{}, int64(0), nil)
	repo.EXPECT().SavePins(gomock.Any(), []uuid.UUID{src.ID}, int64(1)).Return(failure)
	// Act
	got, err := service.New(repo, tx).PinSource(context.Background(), src.ID)
	// Assert
	require.ErrorIs(t, err, failure)
	require.Nil(t, got)
}
