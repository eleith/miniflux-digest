package view

import (
	"miniflux-digest/internal/config"

	"google.golang.org/genai"
)

const storyDiscoveryPrompt = `Find articles about the same specific event, release, or discussion, even when they approach it from different angles.
Return sub_groups with a short story title and at least two entry_ids from this batch. Do not group articles merely because they share a broad topic. Leave standalone articles out of the response. Use each entry ID at most once.`

const storyTopicPrompt = `Assign each unit to one broad topic. A unit can be an entire story or a standalone article. Classify it as a whole; never split a story.
If categories are supplied, use their exact titles or "Uncategorized" when none fits. Otherwise choose concise, broad topic titles and reuse them for related units.
Return groups with title and unit_ids. Include every supplied unit ID exactly once.`

type storyTopicInput struct {
	Categories []config.ConfigCategory `json:"categories,omitempty"`
	Units      []storyUnitDescription  `json:"units"`
}

type storyUnitDescription struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Headlines []string `json:"headlines,omitempty"`
	FeedTitle string   `json:"feed_title,omitempty"`
	Excerpt   string   `json:"excerpt,omitempty"`
}

func describeStoryUnits(units []storyUnit) []storyUnitDescription {
	const maxHeadlines = 3
	descriptions := make([]storyUnitDescription, 0, len(units))
	for _, unit := range units {
		description := storyUnitDescription{ID: unit.id(), Title: unit.title}
		if len(unit.entries) == 1 {
			entry := prepareLLMEntries(unit.entries)[0]
			description.Title = entry.Title
			description.FeedTitle = entry.FeedTitle
			description.Excerpt = entry.Content
		} else {
			for _, entry := range unit.entries[:min(len(unit.entries), maxHeadlines)] {
				description.Headlines = append(description.Headlines, entry.Title)
			}
		}
		descriptions = append(descriptions, description)
	}
	return descriptions
}

type storyTopicResponse struct {
	Groups []struct {
		Title   string  `json:"title"`
		UnitIDs []int64 `json:"unit_ids"`
	} `json:"groups"`
}

var storyTopicResponseSchema = &genai.Schema{
	Type:     genai.TypeObject,
	Required: []string{"groups"},
	Properties: map[string]*genai.Schema{
		"groups": {
			Type: genai.TypeArray,
			Items: &genai.Schema{
				Type:     genai.TypeObject,
				Required: []string{"title", "unit_ids"},
				Properties: map[string]*genai.Schema{
					"title":    {Type: genai.TypeString},
					"unit_ids": {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeInteger}},
				},
			},
		},
	},
}
