package view

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"

	"miniflux-digest/internal/app/services"
	"miniflux-digest/internal/config"
	"miniflux-digest/internal/llm"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/utils"

	"google.golang.org/genai"
)

const (
	uncategorizedTopic = "Uncategorized"
	failedTopic        = "Uncategorized - Topic Assignment Failed"
)

// A unit is either an intact story or one standalone article. The first
// member's entry ID identifies the unit; Gemini never controls its membership.
type storyUnit struct {
	title           string
	entries         []*models.Entry
	discoveryFailed bool
}

func (u storyUnit) id() int64 { return u.entries[0].ID }

func buildStoryFirstDigest(entries []*models.Entry, ctx context.Context, llmService services.LLMService, categories []config.ConfigCategory) []*models.PrimaryGroupDigestData {
	if len(entries) == 0 {
		return nil
	}
	units := discoverStoryUnits(ctx, llmService, entries)
	if len(units) == 0 {
		log.Print("All story discovery batches failed, falling back to category or date grouping.")
		return finishStoryTopics(fallbackAIGroups(entries))
	}
	topics, failed := assignStoryTopics(ctx, llmService, units, categories)
	if len(topics) == 0 {
		log.Print("All story topic assignment batches failed, falling back to category or date grouping.")
		return finishStoryTopics(fallbackAIGroups(entries))
	}

	groups := make([]*models.PrimaryGroupDigestData, 0, len(topics)+1)
	for _, title := range slices.Sorted(maps.Keys(topics)) {
		groups = append(groups, storyTopic(title, topics[title]))
	}
	if len(failed) > 0 {
		groups = append(groups, storyTopic(failedTopic, failed))
	}
	return finishStoryTopics(groups)
}

func discoverStoryUnits(ctx context.Context, llmService services.LLMService, entries []*models.Entry) []storyUnit {
	batches, failures := llm.ProcessInChunks(entries, MaxEntriesPerJob, func(batch []*models.Entry) ([]storyUnit, error) {
		var response SubGroupingResponse
		err := requestStoryGrouping(ctx, llmService, storyDiscoveryPrompt, SubGroupingResponseSchema, prepareLLMEntries(batch), &response)
		if err != nil {
			return nil, err
		}
		return storyUnitsFromBatch(batch, response), nil
	})
	if len(batches) == 0 {
		return nil
	}

	var units []storyUnit
	for _, batch := range batches {
		units = append(units, batch...)
	}
	for _, batch := range failures {
		for _, entry := range batch {
			units = append(units, storyUnit{entries: []*models.Entry{entry}, discoveryFailed: true})
		}
	}
	slices.SortFunc(units, compareStoryUnits)
	return units
}

func storyUnitsFromBatch(batch []*models.Entry, response SubGroupingResponse) []storyUnit {
	var units []storyUnit
	claimed := make(map[int64]bool, len(batch))
	for _, candidate := range response.SubGroups {
		title := strings.TrimSpace(candidate.Title)
		if title == "" || strings.EqualFold(title, uncategorizedTopic) {
			continue
		}
		proposed := make(map[int64]bool, len(candidate.EntryIDs))
		for _, id := range candidate.EntryIDs {
			proposed[id] = true
		}
		var members []*models.Entry
		for _, entry := range batch {
			if proposed[entry.ID] && !claimed[entry.ID] {
				members = append(members, entry)
			}
		}
		if len(members) < 2 {
			continue
		}
		for _, entry := range members {
			claimed[entry.ID] = true
		}
		units = append(units, storyUnit{title: title, entries: members})
	}
	for _, entry := range batch {
		if !claimed[entry.ID] {
			units = append(units, storyUnit{entries: []*models.Entry{entry}})
		}
	}
	return units
}

func assignStoryTopics(ctx context.Context, llmService services.LLMService, units []storyUnit, categories []config.ConfigCategory) (map[string][]storyUnit, []storyUnit) {
	allowed := make(map[string]bool, len(categories))
	for _, category := range categories {
		allowed[category.Title] = true
	}
	batches, failures := llm.ProcessInChunks(units, MaxEntriesPerJob, func(batch []storyUnit) (map[string][]storyUnit, error) {
		payload := storyTopicInput{Categories: categories, Units: describeStoryUnits(batch)}
		var response storyTopicResponse
		err := requestStoryGrouping(ctx, llmService, storyTopicPrompt, storyTopicResponseSchema, payload, &response)
		if err != nil {
			return nil, err
		}
		return topicsFromStoryBatch(batch, response, allowed), nil
	})

	topics := make(map[string][]storyUnit)
	for _, batch := range batches {
		for title, units := range batch {
			topics[title] = append(topics[title], units...)
		}
	}
	var failed []storyUnit
	for _, batch := range failures {
		failed = append(failed, batch...)
	}
	return topics, failed
}

func topicsFromStoryBatch(batch []storyUnit, response storyTopicResponse, allowed map[string]bool) map[string][]storyUnit {
	topics := make(map[string][]storyUnit)
	unassigned := make(map[int64]storyUnit, len(batch))
	for _, unit := range batch {
		unassigned[unit.id()] = unit
	}
	for _, group := range response.Groups {
		title := strings.TrimSpace(group.Title)
		if title == "" {
			continue
		}
		if len(allowed) > 0 {
			title = group.Title
			if !allowed[title] && title != uncategorizedTopic {
				continue
			}
		}
		for _, id := range group.UnitIDs {
			if unit, ok := unassigned[id]; ok {
				topics[title] = append(topics[title], unit)
				delete(unassigned, id)
			}
		}
	}
	for _, unit := range batch {
		if _, ok := unassigned[unit.id()]; ok {
			topics[uncategorizedTopic] = append(topics[uncategorizedTopic], unit)
		}
	}
	return topics
}

func compareStoryUnits(a, b storyUnit) int {
	if byDate := a.entries[0].Date.Compare(b.entries[0].Date); byDate != 0 {
		return byDate
	}
	return cmp.Compare(a.id(), b.id())
}

func storyTopic(title string, units []storyUnit) *models.PrimaryGroupDigestData {
	group := &models.PrimaryGroupDigestData{Title: title}
	var allEntries, other, discoveryFailed []*models.Entry
	slices.SortFunc(units, compareStoryUnits)
	for _, unit := range units {
		allEntries = append(allEntries, unit.entries...)
		switch {
		case unit.discoveryFailed:
			discoveryFailed = append(discoveryFailed, unit.entries...)
		case len(unit.entries) == 1:
			other = append(other, unit.entries...)
		default:
			group.SubGroups = append(group.SubGroups, storySection(unit.title, unit.entries, true))
		}
	}
	if len(other) > 0 {
		group.SubGroups = append(group.SubGroups, storySection("Other entries", other, false))
	}
	if len(discoveryFailed) > 0 {
		group.SubGroups = append(group.SubGroups, storySection("Story grouping failed", discoveryFailed, false))
	}
	group.TotalEntries = len(allEntries)
	group.TotalFeeds = getUniqueFeedIDs(allEntries)
	return group
}

func storySection(title string, entries []*models.Entry, isStory bool) *models.EntryGroup {
	return &models.EntryGroup{
		Title:        title,
		Slug:         utils.Slugify(title),
		Entries:      entries,
		TotalEntries: len(entries),
		TotalFeeds:   getUniqueFeedIDs(entries),
		IsStory:      isStory,
	}
}

func finishStoryTopics(groups []*models.PrimaryGroupDigestData) []*models.PrimaryGroupDigestData {
	finishAITopics(groups)
	used := make(map[string]bool, len(groups))
	for i, group := range groups {
		base := utils.Slugify(group.Title)
		if base == "" {
			base = "topic"
		}
		slug := base
		for n := 2; used[slug]; n++ {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		used[slug] = true
		group.ID = int64(i + 1)
		group.Slug = slug
	}
	return groups
}

func requestStoryGrouping(ctx context.Context, llmService services.LLMService, prompt string, schema *genai.Schema, input any, response any) error {
	payload, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode story grouping input: %w", err)
	}
	return llmService.GenerateContentWithResponse(ctx, prompt+"\n"+string(payload), schema, response)
}
