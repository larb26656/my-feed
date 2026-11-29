package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	sourceapi "github.com/larb26656/my-feed/backend/internal/modules/source/api"
	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

func TestAcceptsPushSubmission(t *testing.T) {
	// Arrange
	t.Run("active push", func(t *testing.T) {
		err := sourceapi.SourceRef{Type: sourceapi.SourceTypePush, Active: true}.AcceptsPushSubmission()
		require.NoError(t, err)
	})

	t.Run("non-push", func(t *testing.T) {
		err := sourceapi.SourceRef{Type: sourceapi.SourceTypeRSS, Active: true}.AcceptsPushSubmission()
		require.Error(t, err)
		var appErr *apperr.AppError
		require.ErrorAs(t, err, &appErr)
		require.Equal(t, apperr.InvalidInput.Code, appErr.Code)
	})

	t.Run("deactivated push", func(t *testing.T) {
		err := sourceapi.SourceRef{Type: sourceapi.SourceTypePush, Active: false}.AcceptsPushSubmission()
		require.Error(t, err)
		var appErr *apperr.AppError
		require.ErrorAs(t, err, &appErr)
		require.Equal(t, domain.ErrSourceDeactivated.Code, appErr.Code)
	})
}
