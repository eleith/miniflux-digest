package templates

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"

	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"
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
			{ID: 1, Title: "First article", URL: "https://publisher.test/first", ReaderURL: "https://reader.test/rss/feed/4/entry/1"},
			{ID: 2, Title: "Second article", URL: "https://publisher.test/second"},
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
		DigestHost:   "https://digest.test",
	}

	var buf bytes.Buffer
	if err := ArchiveTemplate.Execute(&buf, data); err != nil {
		t.Fatalf("Failed to execute ArchiveTemplate: %v", err)
	}
	_, section, ok := strings.Cut(mainContent(t, buf.String()), `<details class="topic-section" open>`)
	if !ok {
		t.Fatal("archive missing an open topic section")
	}
	for _, want := range []string{
		`<h2 class="topic-section-title">Test SubGroup Title <span class="topic-section-count">(2)</span></h2>`,
		`<section class="entry" data-entry-id="1">`,
		`<details class="entry">`,
		`First article`,
		`<span class="entry-viewed-label">Viewed</span>`,
	} {
		if !strings.Contains(section, want) {
			t.Errorf("topic section missing %q", want)
		}
	}
	first, second, ok := strings.Cut(section, `<section class="entry" data-entry-id="2">`)
	if !ok {
		t.Fatal("archive missing second article")
	}
	for _, want := range []string{
		`<a href="https://publisher\.test/first"[^>]*\sdata-link-external>permalink</a>`,
		`<a href="https://reader\.test/rss/feed/4/entry/1"[^>]*\sdata-link-internal>source</a>`,
	} {
		if !regexp.MustCompile(want).MatchString(first) {
			t.Errorf("first article missing anchor matching %q", want)
		}
	}
	if !regexp.MustCompile(`<a href="https://publisher\.test/second"[^>]*\sdata-link-external>permalink</a>`).MatchString(second) {
		t.Error("article without a reader URL should have a permalink")
	}
	if regexp.MustCompile(`<a\s[^>]*\sdata-link-internal[\s=>]`).MatchString(second) {
		t.Error("article without a reader URL must not have a source link")
	}
	if !strings.Contains(buf.String(), `content="https://digest.test/digests/test-primary-group-title.html"`) {
		t.Error("archive missing digest URL")
	}
}

func TestEmailTemplateExecution(t *testing.T) {
	data := models.OverviewTemplateData{
		Entries:   testutil.NewMockEntries(),
		FeedIcons: testutil.NewMockFeedIcons(),
	}
	textData := &EmailTemplateData{
		OverviewTemplateData: data,
		URL:                  "https://example.com",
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
		Entries:       testutil.NewMockEntries(),
		GeneratedDate: time.Now(),
		FeedIcons:     testutil.NewMockFeedIcons(),

		TotalEntries: 192,
		TotalFeeds:   3,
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
	_, cards, ok := strings.Cut(mainContent(t, buf.String()), `data-slug="category-a">`)
	if !ok {
		t.Fatal("overview missing Category A card")
	}
	cardA, cardB, ok := strings.Cut(cards, `data-slug="category-b">`)
	if !ok {
		t.Fatal("overview missing Category B card")
	}
	for _, want := range []string{
		`<ul class="story-preview" role="list">`,
		`<li>A &amp; &lt;B&gt;</li>`,
		`<div class="entry-meta-tab">189 entries</div>`,
		`<div class="entry-meta-tab">2 feeds</div>`,
		`<div class="entry-meta-tab">21 stories</div>`,
	} {
		if !strings.Contains(cardA, want) {
			t.Errorf("Category A card missing %q", want)
		}
	}
	for _, card := range []struct {
		markup string
		id     string
		slug   string
		title  string
	}{
		{cardA, "0", "category-a", "Category A"},
		{cardB, "1", "category-b", "Category B"},
	} {
		heading := regexp.MustCompile(`<h3 class="entry-card-title" id="topic-` + card.id + `">\s*<a href="digests/` + card.slug + `\.html" class="entry-link">` + card.title + `</a>\s*</h3>`)
		button := `<button type="button" class="mark-as-read-button" id="read-action-` + card.id + `" aria-labelledby="read-action-` + card.id + ` topic-` + card.id + `">Mark as read</button>`
		if strings.Contains(card.markup, "<summary") || !heading.MatchString(card.markup) || !strings.Contains(card.markup, button) {
			t.Errorf("%s card must have a title link and a separate button labelled with its title", card.title)
		}
	}
	if !strings.Contains(cardB, `<div class="entry-meta-tab">1 feed</div>`) {
		t.Error("Category B card missing its feed count")
	}
	if strings.Contains(cardB, `class="story-preview"`) || strings.Contains(cardB, `stories</div>`) {
		t.Error("Category B card should not show a preview or story count")
	}
}

func mainContent(t *testing.T, page string) string {
	t.Helper()
	landmarks := regexp.MustCompile(`<main\b[^>]*>`).FindAllStringIndex(page, -1)
	if len(landmarks) != 1 {
		t.Fatal("expected one main landmark")
	}
	content, _, ok := strings.Cut(page[landmarks[0][1]:], `</main>`)
	if !ok {
		t.Fatal("main landmark is not closed")
	}
	return content
}
