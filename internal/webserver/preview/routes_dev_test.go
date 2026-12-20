//go:build devpreview

package preview_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"miniflux-digest/internal/themes"
	"miniflux-digest/internal/webserver"

	"github.com/stretchr/testify/require"
)

func TestPreviewServesThemedDigestWithIsolatedVisitState(t *testing.T) {
	const themeID = "harbor"
	catalog, err := themes.Catalog()
	require.NoError(t, err)
	index := slices.IndexFunc(catalog, func(preset themes.Theme) bool { return preset.ID == themeID })
	require.NotEqual(t, -1, index, "missing test theme")
	marker := "--background-color: " + catalog[index].Light.PageBackground + ";"
	mux := webserver.SetupServer(t.TempDir(), themeID)

	fetch := func(path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	preview := func(path string) (body, visitPrefix string) {
		response := fetch(path)
		require.Equal(t, http.StatusOK, response.Code, path)
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"), path)
		body = response.Body.String()
		require.Contains(t, body, marker, path)
		_, attr, found := strings.Cut(body, `data-visit-state-prefix="`)
		require.True(t, found, "missing visit namespace on %s", path)
		visitPrefix, _, found = strings.Cut(attr, `"`)
		require.True(t, found && strings.HasPrefix(visitPrefix, "preview:") && visitPrefix != "preview:", path)
		return body, visitPrefix
	}

	const topic = "digests/city-life.html"
	overview, overviewPrefix := preview("/preview/")
	require.Contains(t, overview, `href="`+topic+`"`)
	topicBody, topicPrefix := preview("/preview/" + topic)
	require.Contains(t, topicBody, "The central library reopens on Saturday")
	require.Equal(t, overviewPrefix, topicPrefix)
	require.Equal(t, http.StatusNotFound, fetch("/preview/digests/missing.html").Code)
}
