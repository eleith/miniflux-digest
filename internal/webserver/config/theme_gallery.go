package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"miniflux-digest/internal/models"
	"miniflux-digest/internal/templates"
	"miniflux-digest/internal/themes"
)

//go:embed theme-gallery.gohtml
var themeGallerySource string

var themeGallery = template.Must(parseThemeGallery())

func parseThemeGallery() (*template.Template, error) {
	page, err := templates.ParseArticleCard(template.New("theme gallery"))
	if err != nil {
		return nil, err
	}
	return page.Parse(themeGallerySource)
}

func RegisterRoutes(mux *http.ServeMux) {
	var html bytes.Buffer
	err := renderThemeGallery(&html)
	if err != nil {
		log.Printf("Error rendering theme gallery: %v", err)
	}
	mux.HandleFunc("GET /config/themes", func(w http.ResponseWriter, _ *http.Request) {
		if err != nil {
			http.Error(w, "Could not render theme gallery", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(html.Bytes()); err != nil {
			log.Printf("Error sending theme gallery: %v", err)
		}
	})
}

type galleryMode struct {
	Name   string
	Scheme string
	CSS    template.CSS
}

type galleryTheme struct {
	ID    string
	Modes [2]galleryMode
}

type galleryFamily struct {
	ID     string
	Themes []galleryTheme
}

type galleryArticle struct {
	Caption string
	Card    templates.ArticleCard
}

type galleryData struct {
	Families []galleryFamily
	Articles []galleryArticle
}

func galleryArticles() []galleryArticle {
	entry := func(id int64, title string) *models.Entry {
		return &models.Entry{
			ID: id, Title: title, FeedTitle: "City Desk",
			Date: time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC),
			URL:  "https://example.com/article", ReaderURL: "https://example.com/reader",
			Content: `<p>The new reading room opens Saturday. <a href="https://example.com/events">See the program</a> for talks and workshops.</p>`,
		}
	}
	return []galleryArticle{
		{Caption: "Initially unvisited", Card: templates.ArticleCard{Entry: entry(1, "Library reopening")}},
		{Caption: "Initially selected", Card: templates.ArticleCard{Entry: entry(2, "A new reading room"), Active: true}},
		{Caption: "Initially visited", Card: templates.ArticleCard{Entry: entry(3, "Library opening hours"), Visited: true}},
	}
}

func renderThemeGallery(w io.Writer) error {
	catalog, err := themes.Catalog()
	if err != nil {
		return fmt.Errorf("load theme catalog: %w", err)
	}
	slices.SortFunc(catalog, func(a, b themes.Theme) int { return strings.Compare(a.ID, b.ID) })
	presets := append([]themes.Theme{{ID: themes.DefaultID}}, catalog...)

	gallery := galleryData{Articles: galleryArticles()}
	for _, theme := range presets {
		light, dark, err := templates.ThemeDeclarations(theme)
		if err != nil {
			return err
		}
		familyID, _, _ := strings.Cut(theme.ID, "-")
		if len(gallery.Families) == 0 || gallery.Families[len(gallery.Families)-1].ID != familyID {
			gallery.Families = append(gallery.Families, galleryFamily{ID: familyID})
		}
		family := &gallery.Families[len(gallery.Families)-1]
		family.Themes = append(family.Themes, galleryTheme{
			ID: theme.ID,
			Modes: [2]galleryMode{
				{Name: "Light", Scheme: "light", CSS: light},
				{Name: "Dark", Scheme: "dark", CSS: dark},
			},
		})
	}
	return themeGallery.Execute(w, gallery)
}
