package templates

import (
	"bytes"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"
	"strings"
	"testing"
	"time"
)

func TestTemplates(t *testing.T) {
	if ArchiveTemplate == nil {
		t.Error("ArchiveTemplate should not be nil")
	}

	if EmailTemplate == nil {
		t.Error("EmailTemplate should not be nil")
	}
}

func TestArchiveTemplateExecution(t *testing.T) {
	mockSubGroup := &models.EntryGroup{
		Title: "Test SubGroup Title",
		Entries: []*models.Entry{
			{ID: 1, Title: "First article"},
			{ID: 2, Title: "Second article"},
		},
		Slug: "test-subgroup-title",
	}

	mockPrimaryGroup := &models.PrimaryGroupDigestData{
		Title:     "Test Primary Group Title",
		Slug:      "test-primary-group-title",
		SubGroups: []*models.EntryGroup{mockSubGroup},
	}

	data := models.GroupedDigestPageData{
		PrimaryGroup: mockPrimaryGroup,
		FeedIcons:    testutil.NewMockFeedIcons(),
		MinifluxHost: "http://localhost:8080",
	}

	var buf bytes.Buffer
	if err := ArchiveTemplate.Execute(&buf, data); err != nil {
		t.Fatalf("Failed to execute ArchiveTemplate: %v", err)
	}
	_, section, ok := strings.Cut(buf.String(), `<details class="topic-section" open>`)
	if !ok {
		t.Fatal("archive missing an open topic section")
	}
	for _, want := range []string{
		`Test SubGroup Title <span class="topic-section-count">(2)</span>`,
		`<section class="entry" data-entry-id="1">`,
		`<details class="entry">`,
		`First article`,
	} {
		if !strings.Contains(section, want) {
			t.Errorf("topic section missing %q", want)
		}
	}
}

func TestEmailTemplateExecution(t *testing.T) {
	data := models.OverviewTemplateData{
		Entries: testutil.NewMockEntries(),
		FeedIcons: testutil.NewMockFeedIcons(),
	}
	textData := &EmailTemplateData{
		OverviewTemplateData: data,
		URL:          "https://example.com",
	}
	var buf bytes.Buffer
	err := EmailTemplate.Execute(&buf, textData)
	if err != nil {
		t.Errorf("Failed to execute EmailTemplate: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("EmailTemplate execution resulted in empty output")
	}
}

func TestOverviewTemplateExecution(t *testing.T) {
	data := models.OverviewTemplateData{
		Entries: testutil.NewMockEntries(),
		GeneratedDate: time.Now(),
		FeedIcons: testutil.NewMockFeedIcons(),
		
		TotalEntries: 192,
		TotalFeeds: 3,
		MinifluxHost: "http://localhost:8080",
		PrimaryGroups: []*models.PrimaryGroupDigestData{
			{
				Title:        "Category A",
				Slug:         "category-a",
				TotalEntries: 189,
				TotalFeeds:   2,
				StoryPreview: &models.StoryPreview{
					Titles:       []string{"A & <B>", "C", "D"},
					TotalStories: 21,
				},
			},
			{Title: "Category B", Slug: "category-b", TotalEntries: 3, TotalFeeds: 1},
		},
	}

	var buf bytes.Buffer
	if err := OverviewTemplate.Execute(&buf, data); err != nil {
		t.Fatalf("Failed to execute OverviewTemplate: %v", err)
	}
	_, cards, ok := strings.Cut(buf.String(), `data-slug="category-a">`)
	if !ok {
		t.Fatal("overview missing Category A card")
	}
	cardA, cardB, ok := strings.Cut(cards, `data-slug="category-b">`)
	if !ok {
		t.Fatal("overview missing Category B card")
	}
	for _, want := range []string{
		`href="digests/category-a.html"`,
		`<ul class="story-preview" role="list">`,
		`<li>A &amp; &lt;B&gt;</li>`,
		`<div class="entry-meta-tab">189 entries</div>`,
		`<div class="entry-meta-tab">2 feeds</div>`,
		`<div class="entry-meta-tab">21 stories</div>`,
		`class="mark-as-read-link">Mark as read</a>`,
	} {
		if !strings.Contains(cardA, want) {
			t.Errorf("Category A card missing %q", want)
		}
	}
	if strings.Count(cardA, "<a ") != 2 {
		t.Error("Category A card should only link to its digest and mark-as-read action")
	}
	if !strings.Contains(cardB, `href="digests/category-b.html"`) {
		t.Error("Category B card missing its digest link")
	}
	if !strings.Contains(cardB, `<div class="entry-meta-tab">1 feed</div>`) {
		t.Error("Category B card missing its feed count")
	}
	if strings.Contains(cardB, `class="story-preview"`) || strings.Contains(cardB, `stories</div>`) {
		t.Error("Category B card should not show a preview or story count")
	}
}
