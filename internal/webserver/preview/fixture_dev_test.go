//go:build devpreview

package preview

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadFixtureDerivesCountsAndStoryPreview(t *testing.T) {
	digest, err := loadFixture(`
date: 2026-12-10T12:00:00Z
default_content: <p>Default article text.</p>
topics:
  - title: City Life
    sections:
      - title: Library reopening
        story: true
        entries:
          - title: The library reopens
            feed: City Desk
            content: <p>Custom article text.</p>
          - title: New library hours
            feed: City Desk
      - title: Other entries
        entries:
          - title: A new park bench
            feed: Public Radio
  - title: Science
    sections:
      - title: Other entries
        entries:
          - title: The river's flood forecast
            feed: Public Radio
`)
	require.NoError(t, err)
	require.Equal(t, 4, digest.TotalEntries)
	require.Equal(t, 2, digest.TotalFeeds)
	require.Len(t, digest.PrimaryGroups, 2)
	city, science := digest.PrimaryGroups[0], digest.PrimaryGroups[1]
	require.Equal(t, "city-life", city.Slug)
	require.Equal(t, 2, city.TotalFeeds)
	require.Equal(t, 3, city.TotalEntries)
	require.Equal(t, []string{"Library reopening"}, city.StoryPreview.Titles)
	require.Equal(t, 1, city.StoryPreview.TotalStories)
	require.Nil(t, science.StoryPreview)
	require.Equal(t, digest.Entries[2].FeedID, digest.Entries[3].FeedID)
	require.Equal(t, "<p>Custom article text.</p>", digest.Entries[0].Content)
	require.Equal(t, "<p>Default article text.</p>", digest.Entries[1].Content)
}

func TestLoadFixtureRejectsInvalidData(t *testing.T) {
	const date = "date: 2026-12-10T12:00:00Z\n"
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{"missing date", "topics: []\n", "needs a date"},
		{"multiple documents", date + "---\ntopics: []\n", "one preview fixture document"},
		{"duplicate topic slugs", date + "topics:\n  - title: City Life\n  - title: City-Life\n", "unique URL slug"},
		{"missing feed", date + `topics:
  - title: City Life
    sections:
      - title: Other entries
        entries:
          - title: A new park bench
`, "need a title and feed"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := loadFixture(test.yaml)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestFixtureEditResetsPreviewReadState(t *testing.T) {
	const date = "date: 2026-12-10T12:00:00Z\n"
	before, err := loadFixture(date + "topics: []\n")
	require.NoError(t, err)
	after, err := loadFixture(date + "topics:\n  - title: City Life\n")
	require.NoError(t, err)
	require.NotEqual(t, before.VisitStatePrefix, after.VisitStatePrefix)
}
