package templates

import (
	"bytes"
	"strings"
	"testing"

	"miniflux-digest/internal/models"

	"github.com/stretchr/testify/require"
)

func TestGroupedDigestLinksRemainAvailableWhenArticlesAreClosed(t *testing.T) {
	pages, err := NewDigestTemplates("")
	require.NoError(t, err)
	data := models.GroupedDigestPageData{
		PrimaryGroup: &models.PrimaryGroupDigestData{SubGroups: []*models.EntryGroup{{
			Entries: []*models.Entry{
				{ID: 1, Title: "First article", URL: "https://publisher.test/first", ReaderURL: "https://reader.test/entry/1"},
				{ID: 2, Title: "Second article", URL: "https://publisher.test/second"},
			},
		}}},
	}
	var page bytes.Buffer
	require.NoError(t, pages.Grouped.Execute(&page, data))
	body := page.String()
	require.Contains(t, body, `class="entries" tabindex="0"`)
	require.Contains(t, body, `<details class="topic-section" open>`)

	first, second, found := strings.Cut(body, `data-entry-id="2"`)
	require.True(t, found, "second article missing")
	firstLinks := articleLinksAfterDisclosure(t, first)
	require.Contains(t, firstLinks, `href="https://publisher.test/first"`)
	require.Contains(t, firstLinks, `href="https://reader.test/entry/1"`)
	require.Contains(t, firstLinks, `data-link-permalink`)
	require.Contains(t, firstLinks, `data-link-source`)

	secondLinks := articleLinksAfterDisclosure(t, second)
	require.Contains(t, secondLinks, `href="https://publisher.test/second"`)
	require.Contains(t, secondLinks, `data-link-permalink`)
	require.NotContains(t, secondLinks, `data-link-source>`)
}

func articleLinksAfterDisclosure(t *testing.T, article string) string {
	t.Helper()
	_, rest, found := strings.Cut(article, `<details class="article-disclosure">`)
	require.True(t, found, "article should start closed")
	disclosure, links, found := strings.Cut(rest, "</details>")
	require.True(t, found, "article disclosure is not closed")
	require.NotContains(t, disclosure, "data-link-permalink")
	require.NotContains(t, disclosure, "data-link-source")
	footer, _, found := strings.Cut(links, "</section>")
	require.True(t, found, "article section is not closed")
	return footer
}

func TestOverviewLinksToTopicsAndEscapesStoryPreviewTitles(t *testing.T) {
	pages, err := NewDigestTemplates("")
	require.NoError(t, err)
	data := models.OverviewTemplateData{PrimaryGroups: []*models.PrimaryGroupDigestData{
		{Title: "With preview", Slug: "with-preview", StoryPreview: &models.StoryPreview{Titles: []string{"A & <B>"}}},
		{Title: "Without preview", Slug: "without-preview"},
	}}
	var page bytes.Buffer
	require.NoError(t, pages.Overview.Execute(&page, data))
	withPreview, withoutPreview, found := strings.Cut(page.String(), `href="digests/without-preview.html"`)
	require.True(t, found, "topic without stories still needs a link")
	require.Contains(t, withPreview, `href="digests/with-preview.html"`)
	require.Contains(t, withPreview, `A &amp; &lt;B&gt;`)
	require.NotContains(t, withoutPreview, `class="story-preview"`)
}
