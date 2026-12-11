package templates

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	textTemplate "text/template"

	"miniflux-digest/internal/themes"
)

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

func renderThemeStylesheet(preset themes.Theme) (template.CSS, error) {
	stylesheet, err := textTemplate.New("theme.css").Funcs(textTemplate.FuncMap{
		"color": func(value string) (string, error) {
			if !hexColor.MatchString(value) {
				return "", fmt.Errorf("invalid theme color %q", value)
			}
			return value, nil
		},
	}).ParseFS(staticFS, "static/theme.css")
	if err != nil {
		return "", fmt.Errorf("parse theme stylesheet: %w", err)
	}
	var css strings.Builder
	if err := stylesheet.Execute(&css, preset); err != nil {
		return "", fmt.Errorf("render theme %q: %w", preset.ID, err)
	}
	return template.CSS(css.String()), nil
}
