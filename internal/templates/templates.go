package templates

import (
	"embed"
	"fmt"
	htmlTemplate "html/template"
	"log"
	"maps"
	textTemplate "text/template"

	"miniflux-digest/internal/models"
	"miniflux-digest/internal/themes"
)

type EmailTemplateData struct {
	models.OverviewTemplateData
	URL            string
	AttachmentHint bool
}

//go:embed *.gohtml *.gotxt
var embedFS embed.FS

var (
	ArchiveTemplate  *htmlTemplate.Template
	OverviewTemplate *htmlTemplate.Template
	EmailTemplate    *textTemplate.Template
)

type DigestTemplates struct {
	Overview *htmlTemplate.Template
	Grouped  *htmlTemplate.Template
}

func NewDigestTemplates(themeID string) (DigestTemplates, error) {
	css, err := themeStylesheet(themeID)
	if err != nil {
		return DigestTemplates{}, err
	}
	funcs := maps.Clone(TemplateFuncs)
	funcs["themeCSS"] = func() htmlTemplate.CSS { return css }
	const overview = "overview.gohtml"
	const grouped = "grouped-entries.gohtml"
	pages, err := htmlTemplate.New(overview).Funcs(funcs).ParseFS(embedFS, overview, grouped)
	if err != nil {
		return DigestTemplates{}, fmt.Errorf("parse digest templates: %w", err)
	}
	return DigestTemplates{Overview: pages.Lookup(overview), Grouped: pages.Lookup(grouped)}, nil
}

func init() {
	pages, err := NewDigestTemplates(themes.DefaultID)
	if err != nil {
		log.Fatalf("Error initializing digest templates: %v", err)
	}
	ArchiveTemplate = pages.Grouped
	OverviewTemplate = pages.Overview

	const email = "email.gotxt"
	EmailTemplate, err = textTemplate.New(email).Funcs(TemplateFuncs).ParseFS(embedFS, email)
	if err != nil {
		log.Fatalf("Error parsing email template: %v", err)
	}
}
