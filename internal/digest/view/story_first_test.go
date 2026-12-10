package view

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

func TestStoryFirstKeepsWholeStoriesInAllowedTopics(t *testing.T) {
	entries := []*models.Entry{
		{ID: 1, FeedID: 11, Title: "Model launch"},
		{ID: 2, FeedID: 22, Title: "Benchmarks for the new model"},
		{ID: 3, Title: "Standalone post"},
		{ID: 4, Title: "No topic returned"},
		{ID: 5, Title: "Invented topic returned"},
	}
	categories := []config.ConfigCategory{
		{Title: "AI Updates", Description: "AI model news"},
		{Title: "AI-Updates", Description: "Research discussions"},
	}
	llm := &mockLLMService{GenerateContentFunc: func(_ context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
		switch schema {
		case SubGroupingResponseSchema:
			return []byte(`{"sub_groups":[{"title":"One real member","entry_ids":[3,3,999]},
				{"title":"Launch coverage","entry_ids":[2,1]},
				{"title":"Repeated member","entry_ids":[2,3]}]}`), nil
		case storyTopicResponseSchema:
			var input storyTopicInput
			if err := decodeStoryPrompt(prompt, &input); err != nil {
				return nil, err
			}
			assert.Equal(t, categories, input.Categories)
			assert.Equal(t, []storyUnitDescription{
				{ID: 1, Title: "Launch coverage", Headlines: []string{entries[0].Title, entries[1].Title}},
				{ID: 3, Title: entries[2].Title},
				{ID: 4, Title: entries[3].Title},
				{ID: 5, Title: entries[4].Title},
			}, input.Units)
			return []byte(`{"groups":[{"title":"Made up","unit_ids":[1,5]},
				{"title":"AI Updates","unit_ids":[1,1]},
				{"title":"AI-Updates","unit_ids":[1,3,999]}]}`), nil
		default:
			return nil, errors.New("unexpected schema")
		}
	}}

	groups := buildStoryFirstDigest(entries, context.Background(), llm, categories)
	assertStoryEntriesExactlyOnce(t, entries, groups)
	require.Len(t, groups, 3)
	launch := testutil.FindPrimaryGroup(groups, "AI Updates")
	require.NotNil(t, launch)
	assert.Equal(t, "ai-updates", launch.Slug)
	assert.Equal(t, 2, launch.TotalEntries)
	assert.Equal(t, 2, launch.TotalFeeds)
	assert.Equal(t, &models.StoryPreview{Titles: []string{"Launch coverage"}, TotalStories: 1}, launch.StoryPreview)
	require.Len(t, launch.SubGroups, 1)
	assert.Equal(t, entries[:2], launch.SubGroups[0].Entries)

	standalone := testutil.FindPrimaryGroup(groups, "AI-Updates")
	require.NotNil(t, standalone)
	assert.Equal(t, "ai-updates-2", standalone.Slug)
	assert.Nil(t, standalone.StoryPreview)
	assert.Equal(t, entries[2:3], standalone.SubGroups[0].Entries)
	uncategorized := testutil.FindPrimaryGroup(groups, uncategorizedTopic)
	require.NotNil(t, uncategorized)
	assert.Equal(t, entries[3:], uncategorized.SubGroups[0].Entries)
}

func TestStoryFirstBatchesAndKeepsPartialFailuresVisible(t *testing.T) {
	entries := make([]*models.Entry, 316)
	for i := range entries {
		entries[i] = &models.Entry{ID: int64(i + 1)}
	}
	llm := &mockLLMService{GenerateContentFunc: func(_ context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
		switch schema {
		case SubGroupingResponseSchema:
			var batch []llmEntry
			if err := decodeStoryPrompt(prompt, &batch); err != nil {
				return nil, err
			}
			if !assert.NotEmpty(t, batch) {
				return nil, errors.New("empty discovery batch")
			}
			switch batch[0].ID {
			case 1:
				assert.Len(t, batch, 150)
				return []byte(`{"sub_groups":[{"title":"Same headline","entry_ids":[1,2,151]}]}`), nil
			case 151:
				assert.Len(t, batch, 150)
				return nil, errors.New("story discovery unavailable")
			case 301:
				assert.Len(t, batch, 16)
				return []byte(`{"sub_groups":[{"title":"Same headline","entry_ids":[301,302,3]}]}`), nil
			}
		case storyTopicResponseSchema:
			var input storyTopicInput
			if err := decodeStoryPrompt(prompt, &input); err != nil {
				return nil, err
			}
			if !assert.NotEmpty(t, input.Units) {
				return nil, errors.New("empty topic batch")
			}
			switch input.Units[0].ID {
			case 1:
				assert.Len(t, input.Units, 150)
				return []byte(`{"groups":[{"title":"Tech","unit_ids":[1,151]}]}`), nil
			case 152:
				assert.Len(t, input.Units, 150)
				assert.Equal(t, int64(301), input.Units[149].ID)
				return nil, errors.New("topic classification unavailable")
			case 303:
				assert.Len(t, input.Units, 14)
				return []byte(`{"groups":[{"title":" Tech ","unit_ids":[301,303]}]}`), nil
			}
		}
		return nil, fmt.Errorf("unexpected request with schema %p", schema)
	}}

	groups := buildStoryFirstDigest(entries, context.Background(), llm, nil)
	assertStoryEntriesExactlyOnce(t, entries, groups)
	require.Len(t, groups, 3)
	tech := testutil.FindPrimaryGroup(groups, "Tech")
	require.NotNil(t, tech)
	require.Len(t, tech.SubGroups, 3)
	assert.Equal(t, entries[:2], requireStorySection(t, tech, "Same headline").Entries)
	assert.Equal(t, entries[302:303], requireStorySection(t, tech, "Other entries").Entries)
	assert.Equal(t, entries[150:151], requireStorySection(t, tech, "Story grouping failed").Entries)
	failed := testutil.FindPrimaryGroup(groups, failedTopic)
	require.NotNil(t, failed)
	assert.Equal(t, entries[300:302], requireStorySection(t, failed, "Same headline").Entries)
	assert.Equal(t, entries[151:300], requireStorySection(t, failed, "Story grouping failed").Entries)
	require.NotNil(t, failed.StoryPreview)
	assert.Equal(t, 1, failed.StoryPreview.TotalStories)
}

func TestStoryFirstFallsBackOnTotalFailure(t *testing.T) {
	entries := []*models.Entry{
		{ID: 1, GroupID: 10, GroupTitle: "Tech News"},
		{ID: 2, GroupID: 20, GroupTitle: "Tech-News"},
	}
	for _, stage := range []string{"discovery", "topics"} {
		t.Run(stage, func(t *testing.T) {
			llm := &mockLLMService{GenerateContentFunc: func(_ context.Context, _ string, schema *genai.Schema) ([]byte, error) {
				if schema == SubGroupingResponseSchema && stage == "topics" {
					return []byte(`{"sub_groups":[]}`), nil
				}
				assert.True(t, stage == "topics" || schema == SubGroupingResponseSchema, "do not call Gemini again after total discovery failure")
				return nil, errors.New("Gemini unavailable")
			}}
			groups := buildStoryFirstDigest(entries, context.Background(), llm, nil)
			assertStoryEntriesExactlyOnce(t, entries, groups)
			require.Len(t, groups, 2)
			assert.Equal(t, "tech-news", groups[0].Slug)
			assert.Equal(t, "tech-news-2", groups[1].Slug)
			assert.Nil(t, groups[0].StoryPreview)
			assert.Nil(t, groups[1].StoryPreview)
		})
	}
}

func TestStoryFirstEmptyDigestMakesNoRequests(t *testing.T) {
	assert.Empty(t, buildStoryFirstDigest(nil, context.Background(), nil, nil))
}

func decodeStoryPrompt(prompt string, target any) error {
	start := strings.LastIndexByte(prompt, '\n')
	if start < 0 {
		return errors.New("missing prompt payload")
	}
	return json.Unmarshal([]byte(prompt[start+1:]), target)
}

func requireStorySection(t *testing.T, group *models.PrimaryGroupDigestData, title string) *models.EntryGroup {
	t.Helper()
	section := testutil.FindSubGroup(group.SubGroups, title)
	require.NotNil(t, section, title)
	return section
}

func assertStoryEntriesExactlyOnce(t *testing.T, entries []*models.Entry, groups []*models.PrimaryGroupDigestData) {
	t.Helper()
	var got []*models.Entry
	for _, group := range groups {
		for _, section := range group.SubGroups {
			got = append(got, section.Entries...)
		}
	}
	assert.ElementsMatch(t, entries, got)
}
