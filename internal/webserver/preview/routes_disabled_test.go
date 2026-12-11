//go:build !devpreview

package preview_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestNormalServerDoesNotServePreview(t *testing.T) {
	mux := webserver.SetupServer(t.TempDir(), "moss-teal")
	for _, path := range []string{"/preview/", "/preview/digests/city-life.html", "/preview/themes"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusNotFound, response.Code, path)
	}
}
