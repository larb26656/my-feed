package entry

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// SetListingClock overrides published, created, and saved timestamps for sort/list API tests.
// Listing queries use these columns directly; the repository update path does not adjust created_at.
func SetListingClock(t testing.TB, db *sql.DB, id uuid.UUID, published, created time.Time, saved *time.Time) {
	t.Helper()
	var savedAt any
	if saved != nil {
		savedAt = saved.UTC().UnixNano()
	}
	result, err := db.Exec(`UPDATE entries SET published_at = ?, created_at = ?, saved_at = ? WHERE id = ?`,
		published.UTC().UnixNano(), created.UTC().UnixNano(), savedAt, id.String())
	require.NoError(t, err)
	affected, err := result.RowsAffected()
	require.NoError(t, err)
	require.Equal(t, int64(1), affected)
}
