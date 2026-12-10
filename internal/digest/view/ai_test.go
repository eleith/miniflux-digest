package view

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

// mockLLMService is a mock implementation of the LLMService for testing.
type mockLLMService struct {
	GenerateContentFunc             func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error)
	GenerateContentWithResponseFunc func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error
}

func (m *mockLLMService) GenerateContent(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
	if m.GenerateContentFunc != nil {
		return m.GenerateContentFunc(ctx, prompt, schema)
	}
	return nil, errors.New("mockLLMService.GenerateContentFunc is not implemented")
}

func (m *mockLLMService) GenerateContentWithResponse(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
	if m.GenerateContentWithResponseFunc != nil {
		return m.GenerateContentWithResponseFunc(ctx, prompt, schema, response)
	}
	// Default implementation for GenerateContentWithResponse
	// This will call GenerateContentFunc and then unmarshal the result
	bytes, err := m.GenerateContent(ctx, prompt, schema)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(bytes, &response); err != nil {
		return fmt.Errorf("failed to parse LLM response in mock: %w", err)
	}
	return nil
}

func assertGroupingSchema(t *testing.T, schema *genai.Schema, groupKey string) {
	t.Helper()
	assert.Contains(t, schema.Required, groupKey)
	groups := schema.Properties[groupKey]
	if assert.NotNil(t, groups) && assert.NotNil(t, groups.Items) {
		assert.Contains(t, groups.Items.Required, "title")
		assert.Contains(t, groups.Items.Required, "entry_ids")
	}
}

func TestGroupAIEntries(t *testing.T) {
	entries := []*models.Entry{
		{ID: 1, Title: "Entry 1", Content: "Content 1", FeedTitle: "Feed 1"},
		{ID: 2, Title: "Entry 2", Content: "Content 2", FeedTitle: "Feed 2"},
		{ID: 3, Title: "Entry 3", Content: "Content 3", FeedTitle: "Feed 1"},
		{ID: 4, Title: "Entry 4", Content: "Content 4", FeedTitle: "Feed 3"},
	}

	t.Run("happy path", func(t *testing.T) {
		mockResp := InitialGroupingResponse{
			Groups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{
				{Title: "Group 1", EntryIDs: []int64{1, 2}},
				{Title: "Group 2", EntryIDs: []int64{3}},
			},
		}
		mockJSON, _ := json.Marshal(mockResp)

		llmService := &mockLLMService{
			GenerateContentWithResponseFunc: func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
				return json.Unmarshal(mockJSON, response)
			},
		}

		rawGroups, groupedIDs, failedChunks := GroupAIEntries(context.Background(), entries, llmService, nil)
		assert.Empty(t, failedChunks)
		assert.NotNil(t, rawGroups)
		assert.Len(t, rawGroups, 2, "Expected 2 grouped")

		assert.Contains(t, rawGroups, "Group 1")
		assert.Len(t, rawGroups["Group 1"], 2)
		assert.Contains(t, rawGroups, "Group 2")
		assert.Len(t, rawGroups["Group 2"], 1)

		assert.Len(t, groupedIDs, 3)
		assert.True(t, groupedIDs[1])
		assert.True(t, groupedIDs[2])
		assert.True(t, groupedIDs[3])
		assert.False(t, groupedIDs[4])
	})

	t.Run("llm service error", func(t *testing.T) {
		llmService := &mockLLMService{
			GenerateContentWithResponseFunc: func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
				return errors.New("llm error")
			},
		}

		_, _, failedChunks := GroupAIEntries(context.Background(), entries, llmService, nil)
		assert.NotEmpty(t, failedChunks)
	})

	t.Run("llm returns invalid json", func(t *testing.T) {
		llmService := &mockLLMService{
			GenerateContentWithResponseFunc: func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
				return json.Unmarshal([]byte(`invalid json`), response)
			},
		}

		_, _, failedChunks := GroupAIEntries(context.Background(), entries, llmService, nil)
		assert.NotEmpty(t, failedChunks)
	})

	t.Run("handles chunking", func(t *testing.T) {
		var largeEntries []*models.Entry
		for i := 0; i < 205; i++ { // 2 chunks: 200 and 5
			largeEntries = append(largeEntries, &models.Entry{ID: int64(i)})
		}

		var callCount int
		var mu sync.Mutex

		llmService := &mockLLMService{
			GenerateContentWithResponseFunc: func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
				mu.Lock()
				callCount++
				mu.Unlock()

				var resp InitialGroupingResponse
				if callCount == 1 { // First chunk
					resp.Groups = []struct {
						Title    string  `json:"title"`
						EntryIDs []int64 `json:"entry_ids"`
					}{
						{Title: "Chunk 1 Group", EntryIDs: []int64{0, 1}},
					}
				} else { // Second chunk
					resp.Groups = []struct {
						Title    string  `json:"title"`
						EntryIDs []int64 `json:"entry_ids"`
					}{
						{Title: "Chunk 2 Group", EntryIDs: []int64{200, 201}},
					}
				}
				return json.Unmarshal([]byte(func() []byte {
					b, _ := json.Marshal(resp)
					return b
				}()), response)
			},
		}

		rawGroups, groupedIDs, failedChunks := GroupAIEntries(context.Background(), largeEntries, llmService, nil)
		assert.Empty(t, failedChunks)
		assert.Equal(t, 2, callCount, "Expected LLM to be called 2 times for 205 entries with chunk size 200")

		assert.Len(t, rawGroups, 2)
		assert.Contains(t, rawGroups, "Chunk 1 Group")
		assert.Len(t, rawGroups["Chunk 1 Group"], 2)
		assert.Contains(t, rawGroups, "Chunk 2 Group")
		assert.Len(t, rawGroups["Chunk 2 Group"], 2)
		assert.Len(t, groupedIDs, 4)
	})
}

func TestConsolidatePrimaryGroups(t *testing.T) {
	t.Run("happy path - consolidation occurs", func(t *testing.T) {
		rawGroups := map[string][]*models.Entry{
			"AI News":                  {{ID: 1}},
			"Machine Learning Updates": {{ID: 2}},
			"Go Programming":           {{ID: 3}},
			"Random Stuff":             {{ID: 4}},
			"Group 5":                  {{ID: 5}},
			"Group 6":                  {{ID: 6}},
			"Group 7":                  {{ID: 7}},
			"Group 8":                  {{ID: 8}},
			"Group 9":                  {{ID: 9}},
			"Group 10":                 {{ID: 10}},
			"Unrelated Group":          {{ID: 11}},
		}

		consolidationResp := ConsolidationResponse{
			ConsolidatedGroups: []struct {
				NewTitle  string   `json:"new_title"`
				OldTitles []string `json:"old_titles"`
			}{
				{NewTitle: "Artificial Intelligence", OldTitles: []string{"AI News", "Machine Learning Updates"}},
				{NewTitle: "Software Development", OldTitles: []string{"Go Programming"}},
				{NewTitle: "Miscellaneous", OldTitles: []string{"Random Stuff", "Group 5", "Group 6", "Group 7", "Group 8", "Group 9", "Group 10"}},
			},
		}
		mockJSON, _ := json.Marshal(consolidationResp)

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				assert.Equal(t, ConsolidationResponseSchema, schema)
				return mockJSON, nil
			},
		}

		consolidated, err := consolidatePrimaryGroups(context.Background(), rawGroups, llmService)
		assert.NoError(t, err)
		assert.Len(t, consolidated, 4, "Expected 3 consolidated groups + 1 unmapped group")

		aiGroup := testutil.FindPrimaryGroup(consolidated, "Artificial Intelligence")
		require.NotNil(t, aiGroup)
		assert.Equal(t, 2, aiGroup.TotalEntries)

		devGroup := testutil.FindPrimaryGroup(consolidated, "Software Development")
		require.NotNil(t, devGroup)
		assert.Equal(t, 1, devGroup.TotalEntries)

		// Test that unmapped groups are preserved
		unrelatedGroup := testutil.FindPrimaryGroup(consolidated, "Unrelated Group")
		require.NotNil(t, unrelatedGroup)
		assert.Equal(t, 1, unrelatedGroup.TotalEntries)
	})

	t.Run("llm service fails - fallback to original groups", func(t *testing.T) {
		rawGroups := map[string][]*models.Entry{
			"Group 1": {{ID: 1}},
			"Group 2": {{ID: 2}},
		}
		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				return nil, errors.New("llm error")
			},
		}

		consolidated, err := consolidatePrimaryGroups(context.Background(), rawGroups, llmService)
		assert.NoError(t, err, "Fallback should not produce an error")
		assert.Len(t, consolidated, 2, "Should fall back to the original number of groups")
	})

	t.Run("too few groups - no consolidation needed", func(t *testing.T) {
		smallRawGroups := map[string][]*models.Entry{"Group 1": {{ID: 1}}}
		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				t.Fatal("LLM service should not be called when there are too few groups")
				return nil, nil
			},
		}

		consolidated, err := consolidatePrimaryGroups(context.Background(), smallRawGroups, llmService)
		assert.NoError(t, err)
		assert.Len(t, consolidated, 1)
	})
}

func TestProcessPrimaryGroupWithAI(t *testing.T) {
	// --- Test Case 1: Small group (no chunking) ---
	t.Run("small group - no chunking", func(t *testing.T) {
		pg := &models.PrimaryGroup{
			ID:    1,
			Title: "Small Group",
			Entries: []*models.Entry{
				{ID: 1, Title: "E1"},
				{ID: 2, Title: "E2"},
			},
		}

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				if schema == SummaryResponseSchema {
					return json.Marshal(SummaryResponse{Summary: "Small group summary"})
				}
				if schema == SubGroupingResponseSchema {
					return json.Marshal(SubGroupingResponse{SubGroups: []struct {
						Title    string  `json:"title"`
						EntryIDs []int64 `json:"entry_ids"`
					}{{Title: "Sub 1", EntryIDs: []int64{1, 2}}}})
				}
				return nil, errors.New("unexpected schema")
			},
		}

		summary, subGroups, err := ProcessPrimaryGroupWithAI(context.Background(), pg, llmService)
		assert.NoError(t, err)
		assert.Equal(t, "Small group summary", summary)
		require.Len(t, subGroups, 1)
		assert.Equal(t, "Sub 1", subGroups[0].Title)
	})

	// --- Test Case 2: Large group (with chunking) ---
	t.Run("large group - with chunking", func(t *testing.T) {
		var entries []*models.Entry
		for i := 0; i < 200; i++ { // Will create 2 chunks of 150
			entries = append(entries, &models.Entry{ID: int64(i)})
		}
		pg := &models.PrimaryGroup{ID: 2, Title: "Large Group", Entries: entries}

		llmService := &mockLLMService{
			GenerateContentWithResponseFunc: func(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
				isLargeChunk := len(prompt) > 10000 // Heuristic to differentiate chunks

				// Summarization
				if strings.Contains(prompt, "You are an expert at summarizing content") && !strings.Contains(prompt, "overviews of large swaths") { // Partial summary call
					return json.Unmarshal([]byte(`{"summary": "Partial summary."}`), response)
				}
				// Summary of summaries call
				if strings.Contains(prompt, "You are an expert at creating overviews of large swaths of web updates and web content.") {
					return json.Unmarshal([]byte(`{"summary": "Final synthesized summary."}`), response)
				}
				// Sub-grouping
				if strings.Contains(prompt, "You are an expert at organizing content") {
					if isLargeChunk {
						return json.Unmarshal([]byte(`{"sub_groups": [{"title": "Chunk 1 Sub-Group", "entry_ids": [0, 1]}]}`), response)
					} else {
						return json.Unmarshal([]byte(`{"sub_groups": [{"title": "Chunk 2 Sub-Group", "entry_ids": [150, 151]}]}`), response)
					}
				}
				return fmt.Errorf("unexpected prompt: %s", prompt)
			},
		}

		summary, subGroups, err := ProcessPrimaryGroupWithAI(context.Background(), pg, llmService)
		assert.NoError(t, err)
		assert.Equal(t, "Final synthesized summary.", summary)
		require.Len(t, subGroups, 3, "Expected 3 sub-groups: 2 from chunks + 1 for ungrouped")

		sg1 := testutil.FindSubGroup(subGroups, "Chunk 1 Sub-Group")
		require.NotNil(t, sg1)
		sg2 := testutil.FindSubGroup(subGroups, "Chunk 2 Sub-Group")
		require.NotNil(t, sg2)
		uncat := testutil.FindSubGroup(subGroups, "Uncategorized")
		require.NotNil(t, uncat)

		assert.Len(t, sg1.Entries, 2)
		assert.Len(t, sg2.Entries, 2)
		assert.Equal(t, 196, uncat.TotalEntries) // 200 total - 4 grouped
	})

	// --- Test Case 3: Failure case ---
	t.Run("large group - with failures", func(t *testing.T) {
		var entries []*models.Entry
		for i := 0; i < 200; i++ {
			entries = append(entries, &models.Entry{ID: int64(i)})
		}
		entries[0].Title = "First batch marker"
		pg := &models.PrimaryGroup{ID: 3, Title: "Failure Group", Entries: entries}

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				firstBatch := strings.Contains(prompt, entries[0].Title)

				// Summarization: one chunk fails
				if strings.Contains(prompt, "You are an expert at summarizing content") && !strings.Contains(prompt, "overviews of large swaths") { // Partial summary call
					if firstBatch {
						return json.Marshal(SummaryResponse{Summary: "Partial summary."})
					}
					return nil, errors.New("summary failed") // Second chunk fails
				}
				// This handles the summary of summaries prompt
				if strings.Contains(prompt, "You are an expert at creating overviews of large swaths of web updates and web content.") {
					return json.Marshal(SummaryResponse{Summary: "Final summary from one chunk."})
				}
				// The successful subgroup reply claims an entry from the failed batch.
				if schema == SubGroupingResponseSchema {
					if firstBatch {
						return []byte(`{"sub_groups":[{"title":"Good Sub-Group","entry_ids":[0,150]}]}`), nil
					}
					return nil, errors.New("sub-grouping failed")
				}
				return nil, fmt.Errorf("unexpected prompt: %s", prompt)
			},
		}

		summary, subGroups, err := ProcessPrimaryGroupWithAI(context.Background(), pg, llmService)
		assert.NoError(t, err) // The function itself shouldn't error

		assert.Contains(t, summary, "Final summary from one chunk.")
		assert.Contains(t, summary, "(Note: 50 entries could not be included") // 200 total - 150 in first chunk = 50 in second

		require.Len(t, subGroups, 3)
		failedSg := testutil.FindSubGroup(subGroups, "Uncategorized - Processing Failed")
		require.NotNil(t, failedSg)
		assert.Equal(t, entries[150:], failedSg.Entries)

		uncat := testutil.FindSubGroup(subGroups, "Uncategorized")
		require.NotNil(t, uncat)
		assert.Equal(t, entries[1:150], uncat.Entries)

		goodSg := testutil.FindSubGroup(subGroups, "Good Sub-Group")
		require.NotNil(t, goodSg)
		assert.Equal(t, entries[:1], goodSg.Entries)
	})
}

func TestBuildDigestDataByAI(t *testing.T) {
	entries := []*models.Entry{
		{ID: 1, Title: "E1", GroupID: 101, GroupTitle: "C1", Date: time.Now()},
		{ID: 2, Title: "E2", GroupID: 101, GroupTitle: "C1", Date: time.Now()},
		{ID: 3, Title: "E3", GroupID: 102, GroupTitle: "C2", Date: time.Now()},
		{ID: 4, Title: "E4", GroupID: 103, GroupTitle: "C3", Date: time.Now()},
	}

	t.Run("happy path with consolidation", func(t *testing.T) {
		// 1. Initial Grouping Response
		groupingResp := InitialGroupingResponse{
			Groups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{
				{Title: "AI News", EntryIDs: []int64{1, 2}},
				{Title: "Dev Stuff", EntryIDs: []int64{3}},
				{Title: "Group 3", EntryIDs: []int64{}},
				{Title: "Group 4", EntryIDs: []int64{}},
				{Title: "Group 5", EntryIDs: []int64{}},
				{Title: "Group 6", EntryIDs: []int64{}},
				{Title: "Group 7", EntryIDs: []int64{}},
				{Title: "Group 8", EntryIDs: []int64{}},
				{Title: "Group 9", EntryIDs: []int64{}},
				{Title: "Group 10", EntryIDs: []int64{}},
				{Title: "Group 11", EntryIDs: []int64{}},
			},
		}
		groupingJSON, _ := json.Marshal(groupingResp)

		// 2. Consolidation Response
		consolidationResp := ConsolidationResponse{
			ConsolidatedGroups: []struct {
				NewTitle  string   `json:"new_title"`
				OldTitles []string `json:"old_titles"`
			}{
				{NewTitle: "Tech", OldTitles: []string{"AI News", "Dev Stuff", "Group 3", "Group 4", "Group 5", "Group 6", "Group 7", "Group 8", "Group 9", "Group 10", "Group 11"}},
			},
		}
		consolidationJSON, _ := json.Marshal(consolidationResp)

		// 3. Summary & Sub-grouping Response
		summaryResp := SummaryResponse{Summary: "Tech summary"}
		summaryJSON, _ := json.Marshal(summaryResp)
		subGroupingResp := SubGroupingResponse{
			SubGroups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{{Title: "Tech Sub-group", EntryIDs: []int64{1, 2, 3}}},
		}
		subGroupingJSON, _ := json.Marshal(subGroupingResp)

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				switch schema {
				case InitialGroupingResponseSchema:
					assertGroupingSchema(t, schema, "groups")
					return groupingJSON, nil
				case ConsolidationResponseSchema:
					return consolidationJSON, nil
				case SummaryResponseSchema:
					return summaryJSON, nil
				case SubGroupingResponseSchema:
					assertGroupingSchema(t, schema, "sub_groups")
					return subGroupingJSON, nil
				default:
					return nil, errors.New("unexpected schema")
				}
			},
		}

		groups := BuildDigestDataByAI(entries, context.Background(), llmService, nil)
		assert.Len(t, groups, 2, "Expected 1 consolidated group + 1 uncategorized")

		techGroup := testutil.FindPrimaryGroup(groups, "Tech")
		require.NotNil(t, techGroup)
		assert.Equal(t, "Tech summary", techGroup.Summary)
		assert.Equal(t, 3, techGroup.TotalEntries)
		assert.Len(t, techGroup.SubGroups, 1)
		assert.Equal(t, "Tech Sub-group", techGroup.SubGroups[0].Title)

		uncategorized := testutil.FindPrimaryGroup(groups, "Uncategorized")
		require.NotNil(t, uncategorized)
		assert.Equal(t, 1, uncategorized.TotalEntries)
		assert.Equal(t, int64(4), uncategorized.SubGroups[0].Entries[0].ID)
	})

	t.Run("strict user mode - no consolidation", func(t *testing.T) {
		userCategories := []config.ConfigCategory{
			{Title: "Strict Cat A", Description: "Engineering tutorials"},
			{Title: "Strict Cat B", Description: "Personal essays"},
		}

		// Entries 1 and 2 fit a category, 3 is explicitly uncategorized, and 4 is omitted.
		groupingResp := InitialGroupingResponse{
			Groups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{
				{Title: "Strict Cat A", EntryIDs: []int64{1}},
				{Title: "Strict Cat B", EntryIDs: []int64{2}},
				{Title: "Uncategorized", EntryIDs: []int64{3}},
			},
		}
		groupingJSON, _ := json.Marshal(groupingResp)

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				if schema == ConsolidationResponseSchema {
					t.Fatal("Consolidation should NOT be called in strict user mode")
				}
				if schema == InitialGroupingResponseSchema {
					for _, category := range userCategories {
						assert.Contains(t, prompt, category.Title)
						assert.Contains(t, prompt, category.Description)
					}
					assert.Contains(t, prompt, `group titled "Uncategorized"`)
					assert.Contains(t, prompt, "every entry ID exactly once")
					return groupingJSON, nil
				}
				
				if schema == SummaryResponseSchema {
					return json.Marshal(SummaryResponse{Summary: "Summary"})
				}
				if schema == SubGroupingResponseSchema {
					// Return dummy subgroup
					return json.Marshal(SubGroupingResponse{SubGroups: []struct {
						Title    string  `json:"title"`
						EntryIDs []int64 `json:"entry_ids"`
					}{}})
				}
				return nil, nil
			},
		}

		groups := BuildDigestDataByAI(entries, context.Background(), llmService, userCategories)
		
		// Expected: Strict Cat A, Strict Cat B, Uncategorized (for 3 & 4)
		assert.Len(t, groups, 3) 
		
		catA := testutil.FindPrimaryGroup(groups, "Strict Cat A")
		assert.NotNil(t, catA)
		
		catB := testutil.FindPrimaryGroup(groups, "Strict Cat B")
		assert.NotNil(t, catB)
		
		uncat := testutil.FindPrimaryGroup(groups, "Uncategorized")
		assert.NotNil(t, uncat)
		assert.Equal(t, 2, uncat.TotalEntries) // Entries 3 and 4
	})

	t.Run("merges ungrouped into existing uncategorized", func(t *testing.T) {
		// Entry 1 & 2 -> "Uncategorized" via LLM
		// Entry 3 -> Ungrouped (should be merged)
		entries := []*models.Entry{
			{ID: 1, Title: "E1"},
			{ID: 2, Title: "E2"},
			{ID: 3, Title: "E3"},
		}

		groupingResp := InitialGroupingResponse{
			Groups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{
				{Title: "Uncategorized", EntryIDs: []int64{1, 2}},
			},
		}
		groupingJSON, _ := json.Marshal(groupingResp)

		// Mock Summary/Sub-grouping for the "Uncategorized" group
		summaryResp := SummaryResponse{Summary: "Uncategorized stuff"}
		summaryJSON, _ := json.Marshal(summaryResp)
		subGroupingResp := SubGroupingResponse{
			SubGroups: []struct {
				Title    string  `json:"title"`
				EntryIDs []int64 `json:"entry_ids"`
			}{{Title: "Uncategorized", EntryIDs: []int64{1, 2}}},
		}
		subGroupingJSON, _ := json.Marshal(subGroupingResp)

		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				switch schema {
				case InitialGroupingResponseSchema:
					return groupingJSON, nil
				case ConsolidationResponseSchema:
					// Should not be called if < 10 groups, but handle just in case
					return nil, nil 
				case SummaryResponseSchema:
					return summaryJSON, nil
				case SubGroupingResponseSchema:
					return subGroupingJSON, nil
				default:
					return nil, errors.New("unexpected schema")
				}
			},
		}

		groups := BuildDigestDataByAI(entries, context.Background(), llmService, nil)
		
		require.Len(t, groups, 1, "Expected exactly 1 group (merged Uncategorized)")
		uncatGroup := groups[0]
		assert.Equal(t, "Uncategorized", uncatGroup.Title)
		
		// Check that it contains all 3 entries (2 from LLM + 1 ungrouped)
		var totalEntries int
		for _, sg := range uncatGroup.SubGroups {
			totalEntries += len(sg.Entries)
		}
		assert.Equal(t, 3, totalEntries, "Should contain all 3 entries")
	})

	t.Run("fallback to category grouping", func(t *testing.T) {
		llmService := &mockLLMService{
			GenerateContentFunc: func(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
				return nil, errors.New("llm error")
			},
		}

		groups := BuildDigestDataByAI(entries, context.Background(), llmService, nil)
		assert.Len(t, groups, 3, "Should fall back to 3 categories")
	})

	// ... other fallback tests are similar and should still pass ...
}

