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
	themeCSS, err := themeStylesheet(id)
	if err != nil {
		return "", err
	}
	return base + themeCSS, nil
}

func themeStylesheet(id string) (template.CSS, error) {
	if id == "" || id == themes.DefaultID {
		return renderThemeStylesheet(themes.Theme{ID: themes.DefaultID})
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
}).ParseFS(staticFS, "static/default-colors.css", "static/style.css", "static/cards.css", "static/theme.css"))

func renderThemeStylesheet(preset themes.Theme) (template.CSS, error) {
	light, dark, err := ThemeDeclarations(preset)
	if err != nil {
		return "", err
	}
	return renderCSS("theme.css", struct{ Light, Dark template.CSS }{light, dark})
}

// ThemeDeclarations returns each mode's CSS declarations without selectors.
func ThemeDeclarations(preset themes.Theme) (light, dark template.CSS, err error) {
	lightTemplate, darkTemplate := "lightPalette", "darkPalette"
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
	return "    color-scheme: light;\n" + light,
		"    color-scheme: dark;\n" + dark, nil
}

func renderCSS(name string, data any) (template.CSS, error) {
	var css strings.Builder
	if err := stylesheets.ExecuteTemplate(&css, name, data); err != nil {
		return "", fmt.Errorf("render CSS %q: %w", name, err)
	}
	return template.CSS(css.String()), nil
}
