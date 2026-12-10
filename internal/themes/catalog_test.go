package themes_test

import (
	"math"
	"regexp"
	"strconv"
	"testing"

	"miniflux-digest/internal/themes"

	"github.com/stretchr/testify/require"
)

func TestCatalogThemesHaveUniqueIDsAndPalettes(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	require.Len(t, catalog, 48)
	hyphenatedLowercaseWords := regexp.MustCompile(`^[a-z]+(-[a-z]+)+$`)
	ids := make(map[string]bool)
	themeIDByPalettePair := make(map[[2]themes.Palette]string)
	for _, theme := range catalog {
		require.Regexp(t, hyphenatedLowercaseWords, theme.ID)
		require.False(t, ids[theme.ID], "duplicate ID %q", theme.ID)
		ids[theme.ID] = true
		pair := [2]themes.Palette{theme.Light, theme.Dark}
		previousID, duplicate := themeIDByPalettePair[pair]
		require.False(t, duplicate, "%q has the same palettes as %q", theme.ID, previousID)
		themeIDByPalettePair[pair] = theme.ID
	}
}

func TestCatalogThemeContrast(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	for _, theme := range catalog {
		t.Run(theme.ID+"/light", func(t *testing.T) { checkPaletteContrast(t, theme.Light) })
		t.Run(theme.ID+"/dark", func(t *testing.T) { checkPaletteContrast(t, theme.Dark) })
	}
}

func checkPaletteContrast(t *testing.T, palette themes.Palette) {
	t.Helper()
	backgrounds := map[string]string{
		"page": palette.PageBackground, "card": palette.CardBackground, "open": palette.OpenBackground,
		"active": palette.ActiveBackground, "focused link": palette.FocusedLinkBackground,
	}
	foregrounds := []struct {
		name            string
		color           string
		minimumContrast float64
	}{
		{"text", palette.Text, 7},
		{"muted text", palette.MutedText, 7},
		{"link", palette.Link, 7},
		{"visited link", palette.VisitedLink, 7},
		{"focus ring", palette.FocusRing, 3},
		{"active border", palette.ActiveBorder, 3},
	}
	require.Regexp(t, hexColor, palette.DecorativeBorder)
	for _, fg := range foregrounds {
		for name, bg := range backgrounds {
			ratio := contrastRatio(t, fg.color, bg)
			if ratio < fg.minimumContrast {
				t.Errorf("%s %s on %s %s: %.2f:1, want at least %.1f:1", fg.name, fg.color, name, bg, ratio, fg.minimumContrast)
			}
		}
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func contrastRatio(t *testing.T, foreground, background string) float64 {
	t.Helper()
	a, b := luminance(t, foreground), luminance(t, background)
	return (max(a, b) + 0.05) / (min(a, b) + 0.05)
}

func luminance(t *testing.T, color string) float64 {
	t.Helper()
	require.Regexp(t, hexColor, color)
	rgb, err := strconv.ParseUint(color[1:], 16, 24)
	require.NoError(t, err)

	linear := func(channel uint64) float64 {
		v := float64(channel&0xff) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(rgb>>16) + 0.7152*linear(rgb>>8) + 0.0722*linear(rgb)
}
