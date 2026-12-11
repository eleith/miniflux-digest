//go:build devpreview

package preview_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestDevServerServesFixtureAlongsideNormalRoutes(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "")
	for _, test := range []struct {
		path         string
		code         int
		cacheControl string
		body         []string
	}{
		{"/healthcheck", http.StatusOK, "", []string{"OK"}},
		{"/preview/", http.StatusOK, "no-store", []string{`href="digests/city-life.html"`, `href="digests/science.html"`}},
		{"/preview/digests/city-life.html", http.StatusOK, "no-store", []string{"The central library reopens on Saturday"}},
		{"/preview/digests/science.html", http.StatusOK, "no-store", []string{"Where to watch the meteor shower"}},
		{"/preview/digests/missing.html", http.StatusNotFound, "", nil},
	} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		require.Equal(t, test.code, response.Code, test.path)
		require.Equal(t, test.cacheControl, response.Header().Get("Cache-Control"), test.path)
		for _, want := range test.body {
			require.Contains(t, response.Body.String(), want, test.path)
		}
		if test.cacheControl == "no-store" {
			require.Contains(t, response.Body.String(), `data-read-state-prefix="preview:`, test.path)
			require.NotContains(t, response.Body.String(), "color-scheme: light;", test.path)
		}
	}
}

func TestThemeGalleryMatchesSavedCopy(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "moss-teal")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/preview/themes", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"))
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

	ids, err := themes.IDs()
	require.NoError(t, err)
	html := response.Body.String()
	for _, id := range ids {
		require.Contains(t, html, `<h3 id="`+id+`"><code>`+id+`</code></h3>`)
	}
	require.Equal(t, len(ids), strings.Count(html, "<h4>Light mode</h4>"))
	require.Equal(t, len(ids), strings.Count(html, "<h4>Dark mode</h4>"))

	saved, err := os.ReadFile("../../../docs/themes.html")
	require.NoError(t, err)
	require.True(t, bytes.Equal(saved, response.Body.Bytes()), "saved theme gallery is out of date; see docs/themes.md")
}

func TestPreviewDefaultThemeMatchesOmittedTheme(t *testing.T) {
	archiveDir := t.TempDir()
	omitted := webserver.SetupServer(archiveDir, "")
	explicit := webserver.SetupServer(archiveDir, themes.DefaultID)
	for _, path := range []string{"/preview/", "/preview/digests/city-life.html"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		want, got := httptest.NewRecorder(), httptest.NewRecorder()
		omitted.ServeHTTP(want, request)
		explicit.ServeHTTP(got, request)
		require.Equal(t, http.StatusOK, want.Code, path)
		require.Equal(t, http.StatusOK, got.Code, path)
		require.Equal(t, want.Body.String(), got.Body.String(), path)
	}
}

func TestPreviewThemeLeavesSavedArchiveUnchanged(t *testing.T) {
	archiveDir := t.TempDir()
	const saved = "<!doctype html><title>Saved digest</title>"
	require.NoError(t, os.WriteFile(filepath.Join(archiveDir, "saved.html"), []byte(saved), 0600))
	mux := webserver.SetupServer(archiveDir, "moss-teal")
	preview := httptest.NewRecorder()
	mux.ServeHTTP(preview, httptest.NewRequest(http.MethodGet, "/preview/", nil))
	require.Equal(t, http.StatusOK, preview.Code)
	require.Contains(t, preview.Body.String(), "color-scheme: light;")

	archive := httptest.NewRecorder()
	mux.ServeHTTP(archive, httptest.NewRequest(http.MethodGet, "/archive/saved.html", nil))
	require.Equal(t, http.StatusOK, archive.Code)
	require.Equal(t, saved, archive.Body.String())
}

func TestPreviewAppliesSelectedThemeToBothPages(t *testing.T) {
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	for _, preset := range catalog {
		t.Run(preset.ID, func(t *testing.T) {
			mux := webserver.SetupServer(t.TempDir(), preset.ID)
			for _, path := range []string{"/preview/", "/preview/digests/city-life.html"} {
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
				require.Equal(t, http.StatusOK, response.Code, path)
				body := response.Body.String()
				for _, want := range []string{
					"--background-color: " + preset.Light.PageBackground + ";",
					"--entry-link-color: " + preset.Light.Link + ";",
					"--background-color: " + preset.Dark.PageBackground + ";",
					"--entry-link-color: " + preset.Dark.Link + ";",
					"color-scheme: light;",
					"color-scheme: dark;",
				} {
					require.Contains(t, body, want, path)
				}
			}
		})
	}
}
