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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

type aiReply func(string, *genai.Schema) ([]byte, error)

func (reply aiReply) GenerateContent(_ context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
	return reply(prompt, schema)
}

func (reply aiReply) GenerateContentWithResponse(ctx context.Context, prompt string, schema *genai.Schema, response any) error {
	body, err := reply.GenerateContent(ctx, prompt, schema)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, response)
}

func numberedEntries(count int) []*models.Entry {
	entries := make([]*models.Entry, count)
	for i := range entries {
		entries[i] = &models.Entry{ID: int64(i + 1)}
	}
	return entries
}

func primaryMembership(groups []*models.PrimaryGroupDigestData) map[string][]int64 {
	membership := make(map[string][]int64, len(groups))
	for _, group := range groups {
		for _, story := range group.SubGroups {
			for _, entry := range story.Entries {
				membership[group.Title] = append(membership[group.Title], entry.ID)
			}
		}
	}
	return membership
}

func findStory(t *testing.T, groups []*models.EntryGroup, title string) *models.EntryGroup {
	t.Helper()
	for _, group := range groups {
		if group.Title == title {
			return group
		}
	}
	t.Fatalf("missing story %q", title)
	return nil
}

func TestGroupAIEntriesIgnoresDuplicateAndUnknownIDs(t *testing.T) {
	entries := numberedEntries(4)
	reply := aiReply(func(_ string, schema *genai.Schema) ([]byte, error) {
		assert.Contains(t, schema.Required, "groups")
		assert.Contains(t, schema.Properties["groups"].Items.Required, "entry_ids")
		return []byte(`{"groups":[{"title":"News","entry_ids":[1,1,2,99]},{"title":"Other","entry_ids":[2,3]}]}`), nil
	})

	groups, assigned, failed := GroupAIEntries(t.Context(), entries, reply, nil)
	require.Empty(t, failed)
	require.Equal(t, map[string][]*models.Entry{"News": entries[:2], "Other": entries[2:3]}, groups)
	require.Equal(t, map[int64]bool{1: true, 2: true, 3: true}, assigned)
}

func TestBuildDigestDataByAIKeepsEntriesFromFailedInitialBatch(t *testing.T) {
	entries := numberedEntries(201)
	entries[0].Title = "Initial failed batch marker"
	reply := aiReply(func(prompt string, schema *genai.Schema) ([]byte, error) {
		switch schema {
		case InitialGroupingResponseSchema:
			if strings.Contains(prompt, entries[0].Title) {
				return nil, errors.New("initial batch unavailable")
			}
			return []byte(`{"groups":[{"title":"News","entry_ids":[201]}]}`), nil
		case SubGroupingResponseSchema:
			return []byte(`{"sub_groups":[]}`), nil
		default:
			return nil, errors.New("unexpected schema")
		}
	})

	groups := BuildDigestDataByAI(entries, t.Context(), reply, nil)
	require.Len(t, groups, 2)
	membership := primaryMembership(groups)
	require.Equal(t, []int64{201}, membership["News"])
	var recovered []int64
	for title, ids := range membership {
		if strings.HasPrefix(title, "Uncategorized - ") {
			recovered = append(recovered, ids...)
		}
	}
	want := make([]int64, 200)
	for i, entry := range entries[:200] {
		want[i] = entry.ID
	}
	require.ElementsMatch(t, want, recovered)
}

func TestConsolidationPreservesOmittedGroupsAndFallsBackOnProviderError(t *testing.T) {
	original := make(map[string][]*models.Entry)
	want := make(map[string][]int64)
	for _, entry := range numberedEntries(11) {
		title := fmt.Sprintf("Group %d", entry.ID)
		original[title] = []*models.Entry{entry}
		want[title] = []int64{entry.ID}
	}

	t.Run("provider fails above consolidation threshold", func(t *testing.T) {
		called := false
		reply := aiReply(func(_ string, schema *genai.Schema) ([]byte, error) {
			called = true
			assert.Same(t, ConsolidationResponseSchema, schema)
			return nil, errors.New("provider unavailable")
		})
		groups, err := consolidatePrimaryGroups(t.Context(), original, reply)
		require.NoError(t, err)
		require.True(t, called)
		require.Equal(t, want, primaryMembership(groups))
	})

	t.Run("provider omits most original groups", func(t *testing.T) {
		reply := aiReply(func(_ string, _ *genai.Schema) ([]byte, error) {
			return []byte(`{"consolidated_groups":[{"new_title":"Merged","old_titles":["Group 1","Group 2"]}]}`), nil
		})
		groups, err := consolidatePrimaryGroups(t.Context(), original, reply)
		require.NoError(t, err)
		delete(want, "Group 1")
		delete(want, "Group 2")
		want["Merged"] = []int64{1, 2}
		require.Equal(t, want, primaryMembership(groups))
	})
}

func TestStrictAICategoriesAreNotConsolidated(t *testing.T) {
	entries := numberedEntries(13)
	var categories []config.ConfigCategory
	var response InitialGroupingResponse
	want := map[string][]int64{"Uncategorized": {12, 13}}
	for _, entry := range entries[:11] {
		title := fmt.Sprintf("Topic %d", entry.ID)
		categories = append(categories, config.ConfigCategory{Title: title, Description: "Configured category"})
		response.Groups = append(response.Groups, struct {
			Title    string  `json:"title"`
			EntryIDs []int64 `json:"entry_ids"`
		}{Title: title, EntryIDs: []int64{entry.ID}})
		want[title] = []int64{entry.ID}
	}
	response.Groups = append(response.Groups, struct {
		Title    string  `json:"title"`
		EntryIDs []int64 `json:"entry_ids"`
	}{Title: "Uncategorized", EntryIDs: []int64{12}})
	groupingJSON, err := json.Marshal(response)
	require.NoError(t, err)
	reply := aiReply(func(prompt string, schema *genai.Schema) ([]byte, error) {
		switch schema {
		case InitialGroupingResponseSchema:
			assert.Contains(t, prompt, categories[0].Title)
			assert.Contains(t, prompt, categories[0].Description)
			return groupingJSON, nil
		case SubGroupingResponseSchema:
			return []byte(`{"sub_groups":[]}`), nil
		default:
			t.Error("strict grouping must not call consolidation")
			return nil, errors.New("unexpected schema")
		}
	})

	groups := BuildDigestDataByAI(entries, t.Context(), reply, categories)
	require.Len(t, groups, len(want))
	got := primaryMembership(groups)
	for title, ids := range want {
		require.ElementsMatch(t, ids, got[title], title)
	}
}

func TestAIStoriesMergeAcrossBatchesWithoutDroppingEntries(t *testing.T) {
	entries := numberedEntries(151)
	entries[0].Title = "First batch marker"
	reply := aiReply(func(prompt string, schema *genai.Schema) ([]byte, error) {
		assert.Contains(t, schema.Required, "sub_groups")
		assert.Contains(t, schema.Properties["sub_groups"].Items.Required, "entry_ids")
		if strings.Contains(prompt, entries[0].Title) {
			return []byte(`{"sub_groups":[{"title":"Story","entry_ids":[1,2]}]}`), nil
		}
		return []byte(`{"sub_groups":[{"title":"Story ","entry_ids":[151]}]}`), nil
	})

	stories, err := getSubGroupsForGroup(t.Context(), "News", entries, reply)
	require.NoError(t, err)
	require.Len(t, stories, 2)
	story := findStory(t, stories, "Story")
	require.True(t, story.IsStory)
	require.ElementsMatch(t, []*models.Entry{entries[0], entries[1], entries[150]}, story.Entries)
	require.ElementsMatch(t, entries[2:150], findStory(t, stories, "Uncategorized").Entries)
}

func TestAIStoryCannotClaimAnEntryFromAFailedBatch(t *testing.T) {
	entries := numberedEntries(151)
	entries[0].Title = "First batch marker"
	reply := aiReply(func(prompt string, _ *genai.Schema) ([]byte, error) {
		if strings.Contains(prompt, entries[0].Title) {
			return []byte(`{"sub_groups":[{"title":"Story","entry_ids":[1,151]}]}`), nil
		}
		return nil, errors.New("story batch failed")
	})

	stories, err := getSubGroupsForGroup(t.Context(), "News", entries, reply)
	require.NoError(t, err)
	require.Len(t, stories, 3)
	require.Equal(t, entries[:1], findStory(t, stories, "Story").Entries)
	require.ElementsMatch(t, entries[1:150], findStory(t, stories, "Uncategorized").Entries)
	require.Equal(t, entries[150:], findStory(t, stories, "Uncategorized - Processing Failed").Entries)
}

func TestBuildDigestDataByAIFallsBackToMinifluxCategoriesWhenGroupingFails(t *testing.T) {
	entries := []*models.Entry{
		{ID: 1, GroupID: 101, GroupTitle: "Category A", FeedID: 1, FeedTitle: "Feed A"},
		{ID: 2, GroupID: 102, GroupTitle: "Category B", FeedID: 2, FeedTitle: "Feed B"},
	}
	reply := aiReply(func(_ string, _ *genai.Schema) ([]byte, error) { return nil, errors.New("provider unavailable") })
	groups := BuildDigestDataByAI(entries, t.Context(), reply, nil)
	require.Equal(t, map[string][]int64{"Category A": {1}, "Category B": {2}}, primaryMembership(groups))
}
