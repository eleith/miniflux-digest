package view

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"miniflux-digest/internal/models"
)

func TestBuildStoryPreview(t *testing.T) {
	group := func(title string, count int) *models.EntryGroup {
		return &models.EntryGroup{Title: title, Entries: make([]*models.Entry, count)}
	}
	story := func(title string, count int) *models.EntryGroup {
		g := group(title, count)
		g.IsStory = true
		return g
	}

	t.Run("previews three stories and counts all named stories", func(t *testing.T) {
		groups := []*models.EntryGroup{
			group("Unsorted articles", 89),
			story("Zulu", 15),
			story("Largest", 24),
			group("Failed batches", 20),
			story("Second", 21),
			story("Alpha", 15),
			story("Empty", 0),
		}
		originalOrder := slices.Clone(groups)

		assert.Equal(t, &models.StoryPreview{
			Titles:       []string{"Largest", "Second", "Alpha"},
			TotalStories: 4,
		}, buildStoryPreview(groups))
		assert.Equal(t, originalOrder, groups)
	})

	t.Run("counts only the named story", func(t *testing.T) {
		assert.Equal(t, &models.StoryPreview{Titles: []string{"Story"}, TotalStories: 1}, buildStoryPreview([]*models.EntryGroup{
			story("Story", 1),
			group("Unsorted articles", 3),
		}))
	})

	t.Run("omits preview when there are no stories", func(t *testing.T) {
		assert.Nil(t, buildStoryPreview([]*models.EntryGroup{
			group("Unsorted articles", 3),
			group("Failed batches", 2),
			story("Empty", 0),
		}))
	})
}
