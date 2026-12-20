package templates

import (
	"strings"
	"testing"

	"miniflux-digest/internal/themes"

	"github.com/stretchr/testify/require"
)

func TestThemeStylesheet(t *testing.T) {
	css, err := themeStylesheet(themes.DefaultID)
	require.NoError(t, err)
	require.Contains(t, string(css), "color-scheme: light;")
	require.Contains(t, string(css), "color-scheme: dark;")

	_, err = themeStylesheet("Paper-Ember")
	require.ErrorContains(t, err, "unknown theme")
}

func TestThemeStylesheetMapsPaletteRoles(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	require.NotEmpty(t, catalog)
	preset := catalog[0]
	css, err := themeStylesheet(preset.ID)
	require.NoError(t, err)
	light, dark, found := strings.Cut(string(css), "@media (prefers-color-scheme: dark)")
	require.True(t, found, "missing dark mode media query")
	for _, mode := range []struct {
		name, css string
		palette   themes.Palette
	}{
		{"light", light, preset.Light},
		{"dark", dark, preset.Dark},
	} {
		t.Run(mode.name, func(t *testing.T) {
			p := mode.palette
			for variable, value := range map[string]string{
				"background-color":             p.PageBackground,
				"entry-background":             p.CardBackground,
				"entry-active-background":      p.ActiveBackground,
				"entry-interaction-background": p.InteractionBackground,
				"text-color":                   p.Text,
				"entry-meta-text-color":        p.MutedText,
				"entry-link-color":             p.Link,
				"entry-visited-link-color":     p.VisitedLink,
				"entry-border-color":           p.DecorativeBorder,
				"entry-focus-border":           p.FocusRing,
				"entry-active-border":          p.ActiveBorder,
			} {
				require.Contains(t, mode.css, "--"+variable+": "+value+";")
			}
		})
	}
}

func TestThemeStylesheetRejectsInvalidColors(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	require.NotEmpty(t, catalog)

	preset := catalog[0]
	preset.Dark.FocusRing = "#fff; color: red"
	css, err := renderThemeStylesheet(preset)
	require.ErrorContains(t, err, "invalid theme color")
	require.Empty(t, css)
}
