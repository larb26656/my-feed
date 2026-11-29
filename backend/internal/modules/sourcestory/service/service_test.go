package service_test

import (
	"context"
	"github.com/google/uuid"
	entryapi "github.com/larb26656/my-feed/backend/internal/modules/entry/api"
	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/repository"
	story "github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	"github.com/stretchr/testify/require"
	"testing"
)

type entriesStub struct{ entryapi.StoryReader }
type sourcesStub struct{ sourceapi.Reader }
type seenStub struct{ repository.Repository }

func TestRejectsWatermarkIssuedForAnotherSource(t *testing.T) {
	// Arrange
	first, second := uuid.New(), uuid.New()
	token := (entryapi.Watermark{SourceID: first, Boundary: 1}).Encode()
	svc := story.New(entriesStub{}, sourcesStub{}, seenStub{})
	// Act
	err := svc.Acknowledge(context.Background(), second, token)
	// Assert
	require.ErrorContains(t, err, "invalid Source watermark")
}
