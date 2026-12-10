//go:build devpreview

package preview_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestDevServerServesFixtureAlongsideNormalRoutes(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir())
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
			require.Contains(t, response.Body.String(), `data-read-state-prefix="preview:"`, test.path)
		}
	}
}
