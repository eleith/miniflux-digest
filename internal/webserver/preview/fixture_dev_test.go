//go:build devpreview

package preview

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFixtureEditResetsPreviewReadState(t *testing.T) {
	const date = "date: 2026-12-10T12:00:00Z\n"
	before, err := loadFixture(date + "topics: []\n")
	require.NoError(t, err)
	after, err := loadFixture(date + "topics:\n  - title: City Life\n")
	require.NoError(t, err)
	require.NotEqual(t, before.VisitStatePrefix, after.VisitStatePrefix)
}
