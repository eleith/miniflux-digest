package view

import (
	"context"
	"errors"
	"testing"

	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

func TestBuildDigestDataForViewSelectsAIGroupingOrder(t *testing.T) {
	entries := []*models.Entry{{ID: 1}, {ID: 2}}
	tests := []struct {
		name  string
		order string
		calls []string
	}{
		{name: "omitted", calls: []string{"entry topics", "stories"}},
		{name: "topic first", order: config.AIGroupingTopicFirst, calls: []string{"entry topics", "stories"}},
		{name: "story first", order: config.AIGroupingStoryFirst, calls: []string{"stories", "story topics"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			llm := &mockLLMService{GenerateContentFunc: func(_ context.Context, _ string, schema *genai.Schema) ([]byte, error) {
				switch schema {
				case InitialGroupingResponseSchema:
					calls = append(calls, "entry topics")
					return []byte(`{"groups":[{"title":"Tech","entry_ids":[1,2]}]}`), nil
				case SubGroupingResponseSchema:
					calls = append(calls, "stories")
					return []byte(`{"sub_groups":[{"title":"Model release","entry_ids":[1,2]}]}`), nil
				case storyTopicResponseSchema:
					calls = append(calls, "story topics")
					return []byte(`{"groups":[{"title":"Tech","unit_ids":[1]}]}`), nil
				default:
					return nil, errors.New("unexpected schema")
				}
			}}
			digest := config.ConfigDigest{Title: "Daily", View: "ai", AIGroupingOrder: test.order}
			data := BuildDigestDataForView(entries, nil, digest, llm)
			assert.Equal(t, test.calls, calls)
			require.Len(t, data.PrimaryGroups, 1)
			topic := data.PrimaryGroups[0]
			assert.Equal(t, "Tech", topic.Title)
			assert.Equal(t, &models.StoryPreview{Titles: []string{"Model release"}, TotalStories: 1}, topic.StoryPreview)
			assert.Equal(t, 2, topic.TotalEntries)
		})
	}
}
