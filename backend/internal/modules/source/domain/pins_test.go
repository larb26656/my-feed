package domain_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

func TestPinnedSourcesRejectAnEleventhPin(t *testing.T) {
	// Arrange
	pins := domain.NewPins(nil, 0)
	for i := 0; i < 10; i++ {
		require.NoError(t, pins.Pin(uuid.New()))
	}
	// Act
	err := pins.Pin(uuid.New())
	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "SOURCE_PIN_LIMIT", failure.Code)
	require.Len(t, pins.IDs(), 10)
	require.EqualValues(t, 10, pins.Revision())
}

func TestUnpinningAndRepinningAppendsWithoutChangingOtherPins(t *testing.T) {
	// Arrange
	first, second := uuid.New(), uuid.New()
	pins := domain.NewPins([]uuid.UUID{first, second}, 2)
	// Act
	pins.Unpin(first)
	require.NoError(t, pins.Pin(first))
	// Assert
	require.Equal(t, []uuid.UUID{second, first}, pins.IDs())
	require.EqualValues(t, 4, pins.Revision())
}

func TestPinDraftRejectsAStaleRevisionBeforeExaminingItsContents(t *testing.T) {
	// Arrange
	pins := domain.NewPins([]uuid.UUID{uuid.New()}, 4)
	// Act
	err := pins.Replace([]uuid.UUID{uuid.New()}, 3)
	// Assert
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "SOURCE_PINS_STALE", failure.Code)
	require.EqualValues(t, 4, pins.Revision())
}
