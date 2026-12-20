package templates

import (
	"embed"
	"fmt"
	htmlTemplate "html/template"
	"log"
	"maps"
	textTemplate "text/template"

	"miniflux-digest/internal/models"
)

type EmailTemplateData struct {
	models.OverviewTemplateData
	URL            string
	AttachmentHint bool
}

//go:embed *.gohtml *.gotxt
var embedFS embed.FS

var EmailTemplate *textTemplate.Template

type DigestTemplates struct {
	Overview *htmlTemplate.Template
	Grouped  *htmlTemplate.Template
}

type ArticleCard struct {
	*models.Entry
	Visited bool
	Active  bool
}

const articleCardTemplate = "article-card.gohtml"

func ParseArticleCard(page *htmlTemplate.Template) (*htmlTemplate.Template, error) {
	return page.Funcs(TemplateFuncs).ParseFS(embedFS, articleCardTemplate)
}

func NewDigestTemplates(themeID string) (DigestTemplates, error) {
	css, err := digestStylesheet(themeID)
	if err != nil {
		return DigestTemplates{}, err
	}
	funcs := maps.Clone(TemplateFuncs)
	funcs["digestCSS"] = func() htmlTemplate.CSS { return css }
	const overview = "overview.gohtml"
	const grouped = "grouped-entries.gohtml"
	pages, err := htmlTemplate.New(overview).Funcs(funcs).ParseFS(embedFS, overview, grouped, articleCardTemplate)
	if err != nil {
		return DigestTemplates{}, fmt.Errorf("parse digest templates: %w", err)
	}
	return DigestTemplates{Overview: pages.Lookup(overview), Grouped: pages.Lookup(grouped)}, nil
}

func init() {
	const email = "email.gotxt"
	page, err := textTemplate.New(email).Funcs(TemplateFuncs).ParseFS(embedFS, email)
	if err != nil {
		log.Fatalf("Error parsing email template: %v", err)
	}
	EmailTemplate = page
}
