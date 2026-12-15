package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	sourcesvc "github.com/larb26656/my-feed/backend/internal/modules/source/service"
	rss "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/adapter/rss"
	obtainapi "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api"
	obtainmocks "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/api/mocks"
	typesvc "github.com/larb26656/my-feed/backend/internal/modules/sourcetype/service"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPreviewPreservesOriginFailure(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	cause := errors.New("origin unavailable")
	obtain := obtainmocks.NewMockObtainer(ctrl)
	obtain.EXPECT().Obtain(gomock.Any(), gomock.Any()).Return(nil, cause)
	svc := sourcesvc.New(nil, nil)
	registry, err := typesvc.New(rss.Definition(nil))
	require.NoError(t, err)
	svc.SetSourceTypes(registry)
	svc.SetObtainer(obtain)

	// Act
	_, err = svc.Preview(context.Background(), sourceapi.PreviewInput{Type: "rss", Config: map[string]any{"url": "https://example.test/feed"}})
	// Assert
	require.ErrorIs(t, err, cause)
}

func TestPreviewSetsFifteenSecondTimeout(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	obtain := obtainmocks.NewMockObtainer(ctrl)
	obtain.EXPECT().Obtain(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ *obtainapi.Input) ([]obtainapi.PreparedEntry, error) {
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		remaining := time.Until(deadline)
		require.Greater(t, remaining, 14*time.Second)
		require.LessOrEqual(t, remaining, 15*time.Second)
		return nil, context.DeadlineExceeded
	})
	svc := sourcesvc.New(nil, nil)
	registry, err := typesvc.New(rss.Definition(nil))
	require.NoError(t, err)
	svc.SetSourceTypes(registry)
	svc.SetObtainer(obtain)

	// Act
	_, err = svc.Preview(context.Background(), sourceapi.PreviewInput{Type: "rss", Config: map[string]any{"url": "https://example.test/feed"}})
	// Assert
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
