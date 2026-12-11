package templates

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	textTemplate "text/template"

	"miniflux-digest/internal/themes"
)

func digestStylesheet(id string) (template.CSS, error) {
	base, err := renderCSS("style.css", nil)
	if err != nil {
		return "", err
	}
	custom, err := themeStylesheet(id)
	if err != nil {
		return "", err
	}
	return base + custom, nil
}

func themeStylesheet(id string) (template.CSS, error) {
	if id == "" || id == themes.DefaultID {
		return "", nil
	}
	catalog, err := themes.Catalog()
	if err != nil {
		return "", fmt.Errorf("load theme catalog: %w", err)
	}
	for _, preset := range catalog {
		if preset.ID == id {
			return renderThemeStylesheet(preset)
		}
	}
	return "", fmt.Errorf("unknown theme %q", id)
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

var stylesheets = textTemplate.Must(textTemplate.New("stylesheets").Funcs(textTemplate.FuncMap{
	"color": func(value string) (string, error) {
		if !hexColor.MatchString(value) {
			return "", fmt.Errorf("invalid theme color %q", value)
		}
		return value, nil
	},
}).ParseFS(staticFS, "static/default-colors.css", "static/style.css", "static/theme.css"))

func renderThemeStylesheet(preset themes.Theme) (template.CSS, error) {
	css, err := renderCSS("theme.css", preset)
	if err != nil {
		return "", fmt.Errorf("render theme %q: %w", preset.ID, err)
	}
	return css, nil
}

// PaletteCSS returns the light and dark color declarations, without selectors.
func PaletteCSS(preset themes.Theme) (light, dark template.CSS, err error) {
	lightTemplate, darkTemplate := "palette", "palette"
	if preset.ID == themes.DefaultID {
		lightTemplate, darkTemplate = "defaultLight", "defaultDark"
	}
	light, err = renderCSS(lightTemplate, preset.Light)
	if err != nil {
		return "", "", fmt.Errorf("render %s light palette: %w", preset.ID, err)
	}
	dark, err = renderCSS(darkTemplate, preset.Dark)
	if err != nil {
		return "", "", fmt.Errorf("render %s dark palette: %w", preset.ID, err)
	}
	return light, dark, nil
}

func renderCSS(name string, data any) (template.CSS, error) {
	var css strings.Builder
	if err := stylesheets.ExecuteTemplate(&css, name, data); err != nil {
		return "", fmt.Errorf("render CSS %q: %w", name, err)
	}
	return template.CSS(css.String()), nil
}
