package config_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

func TestThemeGalleryShowsBothModesOfEachConfiguredTheme(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/config/themes", nil))
	require.Equal(t, http.StatusOK, response.Code)

	ids, err := themes.IDs()
	require.NoError(t, err)
	sections := galleryModesByTheme(t, response.Body)
	for _, id := range ids {
		require.ElementsMatch(t, []string{"light", "dark"}, sections[id], "gallery modes for %s", id)
	}
}

func galleryModesByTheme(t *testing.T, body io.Reader) map[string][]string {
	t.Helper()
	page, err := html.Parse(body)
	require.NoError(t, err)
	modes := make(map[string][]string)
	var visit func(*html.Node, string)
	visit = func(node *html.Node, theme string) {
		for _, attr := range node.Attr {
			if node.Data == "section" && attr.Key == "aria-labelledby" {
				theme = attr.Val
			}
			if theme != "" && node.Data == "div" && attr.Key == "class" {
				classes := strings.Fields(attr.Val)
				if slices.Contains(classes, "sample") {
					for _, mode := range []string{"light", "dark"} {
						if slices.Contains(classes, mode) {
							modes[theme] = append(modes[theme], mode)
						}
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child, theme)
		}
	}
	visit(page, "")
	return modes
}
