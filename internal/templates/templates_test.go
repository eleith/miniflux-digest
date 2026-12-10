package templates

import (
	"bytes"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/testutil"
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
		Title:   "Test SubGroup Title",
		Entries: testutil.NewMockEntries(),
		Slug:    "test-subgroup-title",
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
	err := ArchiveTemplate.Execute(&buf, data)
	if err != nil {
		t.Errorf("Failed to execute ArchiveTemplate: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("ArchiveTemplate execution resulted in empty output")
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
		
		TotalEntries: 5,
		TotalFeeds: 2,
		MinifluxHost: "http://localhost:8080",
		PrimaryGroups: []*models.PrimaryGroupDigestData{
			{
				Title: "Category A",
				Slug: "category-a",
				SubGroups: []*models.EntryGroup{
					{
						Title: "Feed 1",
						Slug: "feed-1",
						Entries: testutil.NewMockEntries(),
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	err := OverviewTemplate.Execute(&buf, data)
	if err != nil {
		t.Errorf("Failed to execute OverviewTemplate: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("OverviewTemplate execution resulted in empty output")
	}
}
