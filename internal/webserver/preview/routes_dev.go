//go:build devpreview

package preview

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"miniflux-digest/internal/models"
	"miniflux-digest/internal/templates"
)

func RegisterRoutes(mux *http.ServeMux) {
	digest := previewFixture()
	pages := digest.GroupedPages()
	mux.HandleFunc("GET /preview/{$}", func(w http.ResponseWriter, _ *http.Request) {
		renderPreview(w, templates.OverviewTemplate, digest)
	})
	mux.HandleFunc("GET /preview/digests/{file}", func(w http.ResponseWriter, r *http.Request) {
		requestedFile := r.PathValue("file")
		for _, page := range pages {
			if requestedFile == page.PrimaryGroup.Slug+".html" {
				renderPreview(w, templates.ArchiveTemplate, &page)
				return
			}
		}
		http.NotFound(w, r)
	})
}

func renderPreview(w http.ResponseWriter, page *template.Template, data any) {
	var html bytes.Buffer
	if err := page.Execute(&html, data); err != nil {
		log.Printf("Error rendering preview: %v", err)
		http.Error(w, "Could not render preview", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := html.WriteTo(w); err != nil {
		log.Printf("Error sending preview: %v", err)
	}
}

func previewFixture() *models.OverviewTemplateData {
	topics := []struct {
		title, slug, feedTitle, storyTitle string
		headlines                          []string
	}{
		{
			title: "City Life", slug: "city-life", feedTitle: "City Desk", storyTitle: "Library reopening",
			headlines: []string{"The central library reopens on Saturday", "Inside the library's renovated reading rooms"},
		},
		{
			title: "Science", slug: "science", feedTitle: "Science Weekly", storyTitle: "Meteor shower viewing",
			headlines: []string{"Where to watch the meteor shower", "Researchers forecast the meteor shower's peak"},
		},
	}
	date := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	data := &models.OverviewTemplateData{
		DigestTitle:     "Digest Preview",
		GeneratedDate:   date,
		TotalFeeds:      len(topics),
		ReadStatePrefix: "preview:",
	}
	for i, topic := range topics {
		feedID := int64(i + 1)
		story := &models.EntryGroup{Title: topic.storyTitle, IsStory: true}
		for _, headline := range topic.headlines {
			id := int64(len(data.Entries) + 1)
			entry := &models.Entry{
				ID:        id,
				Title:     headline,
				Date:      date,
				FeedID:    feedID,
				FeedTitle: topic.feedTitle,
				URL:       fmt.Sprintf("https://publisher.example.test/articles/%d", id),
				ReaderURL: fmt.Sprintf("https://reader.example.test/feed/%d/entry/%d", feedID, id),
				Content:   `<p>Sample article text with a <a href="https://publisher.example.test/more">link to related coverage</a>.</p>`,
			}
			story.Entries = append(story.Entries, entry)
			data.Entries = append(data.Entries, entry)
		}
		data.PrimaryGroups = append(data.PrimaryGroups, &models.PrimaryGroupDigestData{
			Title:        topic.title,
			Slug:         topic.slug,
			SubGroups:    []*models.EntryGroup{story},
			StoryPreview: &models.StoryPreview{Titles: []string{story.Title}, TotalStories: 1},
			TotalEntries: len(story.Entries),
			TotalFeeds:   1,
		})
	}
	data.TotalEntries = len(data.Entries)
	return data
}
