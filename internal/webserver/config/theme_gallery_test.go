package config_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestThemeGalleryShowsBothModesOfEveryTheme(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "harbor")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/config/themes", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"))

	catalog, err := themes.Catalog()
	require.NoError(t, err)
	builtIn := themes.Theme{
		ID:    themes.DefaultID,
		Name:  "Default",
		Light: themes.Palette{PageBackground: "#f3f4f6", Link: "#1e40af"},
		Dark:  themes.Palette{PageBackground: "#1f2937", Link: "#bfdbfe"},
	}
	presets := append([]themes.Theme{builtIn}, catalog...)
	html := response.Body.String()
	require.Equal(t, len(presets), strings.Count(html, "<h2 id="))
	for _, preset := range presets {
		t.Run(preset.ID, func(t *testing.T) {
			_, afterHeading, found := strings.Cut(html, `<h2 id="`+preset.ID+`">`+preset.Name+`</h2>`)
			require.True(t, found, "missing theme heading")
			pair, _, _ := strings.Cut(afterHeading, "<h2")
			samples := strings.Split(pair, `<div class="sample `)
			require.Len(t, samples, 3, "expected one sample per mode")
			checkThemeSample(t, samples[1], "Light", preset.Light)
			checkThemeSample(t, samples[2], "Dark", preset.Dark)
		})
	}
}

func checkThemeSample(t *testing.T, sample, mode string, palette themes.Palette) {
	t.Helper()
	require.Contains(t, sample, "<h4>"+mode+" mode</h4>")
	require.Contains(t, sample, "--background-color: "+palette.PageBackground+";")
	require.Contains(t, sample, "--entry-link-color: "+palette.Link+";")
	require.Contains(t, sample, `<details class="article-disclosure">`)
}

func TestThemeGalleryIsReadOnly(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/config/themes", nil))
	require.Equal(t, http.StatusMethodNotAllowed, response.Code)
}
