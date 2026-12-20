package templates

import (
	"strings"
	"testing"

	"miniflux-digest/internal/themes"

	"github.com/stretchr/testify/require"
)

func TestOmittedThemeUsesDefault(t *testing.T) {
	explicit, err := themeStylesheet(themes.DefaultID)
	require.NoError(t, err)
	implicit, err := themeStylesheet("")
	require.NoError(t, err)
	require.Equal(t, explicit, implicit)
}

func TestThemeStylesheetSeparatesLightAndDark(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	require.NotEmpty(t, catalog)
	preset := catalog[0]
	css, err := themeStylesheet(preset.ID)
	require.NoError(t, err)
	light, dark, found := strings.Cut(string(css), "@media (prefers-color-scheme: dark)")
	require.True(t, found, "missing dark mode media query")
	require.Contains(t, light, "--background-color: "+preset.Light.PageBackground+";")
	require.Contains(t, dark, "--background-color: "+preset.Dark.PageBackground+";")
}
