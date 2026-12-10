package view

import (
	"cmp"
	"slices"
	"strings"

	"miniflux-digest/internal/models"
)

func buildStoryPreview(subGroups []*models.EntryGroup) *models.StoryPreview {
	const maxPreviewStories = 3
	var stories []*models.EntryGroup
	for _, group := range subGroups {
		if group.IsStory && len(group.Entries) > 0 {
			stories = append(stories, group)
		}
	}
	if len(stories) == 0 {
		return nil
	}

	slices.SortFunc(stories, func(a, b *models.EntryGroup) int {
		if bySize := cmp.Compare(len(b.Entries), len(a.Entries)); bySize != 0 {
			return bySize
		}
		return strings.Compare(a.Title, b.Title)
	})

	shown := min(len(stories), maxPreviewStories)
	titles := make([]string, shown)
	for i, story := range stories[:shown] {
		titles[i] = story.Title
	}
	return &models.StoryPreview{Titles: titles, TotalStories: len(stories)}
}
