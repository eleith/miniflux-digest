//go:build devpreview

package preview

import (
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"miniflux-digest/internal/models"
	"miniflux-digest/internal/utils"

	"gopkg.in/yaml.v3"
)

//go:embed fixture.yaml
var fixtureYAML string

type fixture struct {
	Date           time.Time      `yaml:"date"`
	DefaultContent string         `yaml:"default_content"`
	Topics         []fixtureTopic `yaml:"topics"`
}

type fixtureTopic struct {
	Title    string           `yaml:"title"`
	Sections []fixtureSection `yaml:"sections"`
}

type fixtureSection struct {
	Title   string         `yaml:"title"`
	Story   bool           `yaml:"story"`
	Entries []fixtureEntry `yaml:"entries"`
}

type fixtureEntry struct {
	Title   string `yaml:"title"`
	Feed    string `yaml:"feed"`
	Content string `yaml:"content"`
}

func loadFixture(text string) (*models.OverviewTemplateData, error) {
	var f fixture
	decoder := yaml.NewDecoder(strings.NewReader(text))
	decoder.KnownFields(true)
	if err := decoder.Decode(&f); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return nil, errors.New("expected one preview fixture document")
	} else if !errors.Is(err, io.EOF) {
		return nil, err
	}
	if f.Date.IsZero() {
		return nil, errors.New("preview fixture needs a date")
	}
	data, err := f.digest()
	if err != nil {
		return nil, err
	}
	revision := sha256.Sum256([]byte(text))
	data.VisitStatePrefix = fmt.Sprintf("preview:%x:", revision[:8])
	return data, nil
}

func (f fixture) digest() (*models.OverviewTemplateData, error) {
	data := &models.OverviewTemplateData{GeneratedDate: f.Date}
	feedIDsByTitle := make(map[string]int64)
	slugs := make(map[string]bool)
	for _, topic := range f.Topics {
		slug := utils.Slugify(topic.Title)
		if slug == "" || slugs[slug] {
			return nil, fmt.Errorf("preview topic %q needs a unique URL slug", topic.Title)
		}
		slugs[slug] = true
		group := &models.PrimaryGroupDigestData{Title: topic.Title, Slug: slug}
		topicFeeds := make(map[int64]bool)
		var storyTitles []string
		for _, sampleSection := range topic.Sections {
			section := &models.EntryGroup{Title: sampleSection.Title, IsStory: sampleSection.Story}
			for _, sample := range sampleSection.Entries {
				feedTitle := strings.TrimSpace(sample.Feed)
				if feedTitle == "" || strings.TrimSpace(sample.Title) == "" {
					return nil, fmt.Errorf("preview entries in %q need a title and feed", sampleSection.Title)
				}
				feedID := feedIDsByTitle[feedTitle]
				if feedID == 0 {
					feedID = int64(len(feedIDsByTitle) + 1)
					feedIDsByTitle[feedTitle] = feedID
				}
				topicFeeds[feedID] = true
				content := sample.Content
				if content == "" {
					content = f.DefaultContent
				}
				id := int64(len(data.Entries) + 1)
				entry := &models.Entry{
					ID:        id,
					Title:     sample.Title,
					Date:      f.Date,
					FeedID:    feedID,
					FeedTitle: feedTitle,
					URL:       fmt.Sprintf("https://publisher.example.test/articles/%d", id),
					ReaderURL: fmt.Sprintf("https://reader.example.test/feed/%d/entry/%d", feedID, id),
					Content:   content,
				}
				section.Entries = append(section.Entries, entry)
				data.Entries = append(data.Entries, entry)
			}
			section.TotalEntries = len(section.Entries)
			group.TotalEntries += section.TotalEntries
			group.SubGroups = append(group.SubGroups, section)
			if section.IsStory && section.TotalEntries > 0 {
				storyTitles = append(storyTitles, section.Title)
			}
		}
		group.TotalFeeds = len(topicFeeds)
		if len(storyTitles) > 0 {
			group.StoryPreview = &models.StoryPreview{
				Titles:       storyTitles[:min(3, len(storyTitles))],
				TotalStories: len(storyTitles),
			}
		}
		data.PrimaryGroups = append(data.PrimaryGroups, group)
	}
	data.TotalEntries = len(data.Entries)
	data.TotalFeeds = len(feedIDsByTitle)
	return data, nil
}
