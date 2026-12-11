//go:build devpreview

package preview

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"slices"
	"strings"

	"miniflux-digest/internal/templates"
	"miniflux-digest/internal/themes"
)

//go:embed theme-gallery.gohtml
var themeGallerySource string

var themeGallery = template.Must(template.New("theme gallery").Parse(themeGallerySource))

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
		family, _, _ := strings.Cut(theme.ID, "-")
		if len(families) == 0 || families[len(families)-1].ID != family {
			families = append(families, galleryFamily{ID: family})
		}
		last := &families[len(families)-1]
		last.Themes = append(last.Themes, themePair(theme.ID, light, dark))
	}
	return themeGallery.Execute(w, families)
}
