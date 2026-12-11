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

	"miniflux-digest/internal/templates"
	"miniflux-digest/internal/themes"
)

//go:embed theme-gallery.gohtml
var themeGallerySource string

var themeGallery = template.Must(template.New("theme gallery").Parse(themeGallerySource))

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
	Name string
	CSS  template.CSS
}

type galleryTheme struct {
	ID    string
	Modes [2]galleryMode
}

type galleryFamily struct {
	ID     string
	Themes []galleryTheme
}

func themePair(id string, light, dark template.CSS) galleryTheme {
	return galleryTheme{ID: id, Modes: [2]galleryMode{{"Light", light}, {"Dark", dark}}}
}

func renderThemeGallery(w io.Writer) error {
	catalog, err := themes.Catalog()
	if err != nil {
		return fmt.Errorf("load theme catalog: %w", err)
	}
	slices.SortFunc(catalog, func(a, b themes.Theme) int { return strings.Compare(a.ID, b.ID) })
	presets := append([]themes.Theme{{ID: themes.DefaultID}}, catalog...)

	var families []galleryFamily
	for _, theme := range presets {
		light, dark, err := templates.PaletteCSS(theme)
		if err != nil {
			return err
		}
		familyID, _, _ := strings.Cut(theme.ID, "-")
		if len(families) == 0 || families[len(families)-1].ID != familyID {
			families = append(families, galleryFamily{ID: familyID})
		}
		currentFamily := &families[len(families)-1]
		currentFamily.Themes = append(currentFamily.Themes, themePair(theme.ID, light, dark))
	}
	return themeGallery.Execute(w, families)
}
