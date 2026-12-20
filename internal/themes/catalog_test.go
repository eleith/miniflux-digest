package themes_test

import (
	"testing"

	"miniflux-digest/internal/themes"

	"github.com/stretchr/testify/require"
)

func TestCatalogThemeIDsAreUnique(t *testing.T) {
	ids, err := themes.IDs()
	require.NoError(t, err)
	seen := make(map[string]bool)
	for _, id := range ids {
		require.NotEmpty(t, id)
		require.False(t, seen[id], "duplicate theme ID %q", id)
		seen[id] = true
	}
}
