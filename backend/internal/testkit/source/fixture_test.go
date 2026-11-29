package source_test

import (
	"context"
	"testing"

	"github.com/larb26656/my-feed/backend/internal/modules/source/domain"
	"github.com/larb26656/my-feed/backend/internal/testkit"
	sourcefix "github.com/larb26656/my-feed/backend/internal/testkit/source"
	"github.com/stretchr/testify/require"
)

func TestFixturePersistsCanonicalSourceShapes(t *testing.T) {
	// Arrange
	t.Parallel()
	pool := testkit.NewDatabase(t)
	fix := sourcefix.New(t, pool)
	ctx := context.Background()
	repo := fix.Repo()

	t.Run("manual saved links", func(t *testing.T) {
		src := fix.ManualSavedLinks()
		require.Equal(t, domain.TypeManual, src.Type)
		require.Equal(t, domain.SavedLinksName, src.Name)
		require.True(t, src.Active)
		got, err := repo.GetManualSource(ctx)
		require.NoError(t, err)
		require.Equal(t, src.ID, got.ID)
	})

	t.Run("deactivated push", func(t *testing.T) {
		src := fix.DeactivatedPush("Workflow")
		require.Equal(t, domain.TypePush, src.Type)
		require.False(t, src.Active)
	})

	t.Run("deactivated rss", func(t *testing.T) {
		src := fix.DeactivatedRSS("Paused", "https://example.test/paused")
		require.False(t, src.Active)
		require.Equal(t, "https://example.test/paused", src.RSSURL)
	})

	t.Run("paused rss after update", func(t *testing.T) {
		src := fix.PausedRSS("News", "https://example.test/rss")
		require.False(t, src.Active)
		got, err := repo.GetSourceByID(ctx, src.ID)
		require.NoError(t, err)
		require.False(t, got.Active)
	})
}
