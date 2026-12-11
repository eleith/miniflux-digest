//go:build devpreview

package preview

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"miniflux-digest/internal/templates"
)

func RegisterRoutes(mux *http.ServeMux, themeID string) {
	digest, err := loadFixture(fixtureYAML)
	if err != nil {
		log.Printf("Error loading preview fixture: %v", err)
		registerPreviewError(mux, "Invalid preview fixture; see the server log")
		return
	}
	pageTemplates, err := templates.NewDigestTemplates(themeID)
	if err != nil {
		log.Printf("Error initializing preview templates: %v", err)
		registerPreviewError(mux, "Could not initialize preview templates; see the server log")
		return
	}
	pages := digest.GroupedPages()
	mux.HandleFunc("GET /preview/{$}", func(w http.ResponseWriter, _ *http.Request) {
		renderPreview(w, pageTemplates.Overview, digest)
	})
	mux.HandleFunc("GET /preview/digests/{file}", func(w http.ResponseWriter, r *http.Request) {
		requestedFile := r.PathValue("file")
		for _, page := range pages {
			if requestedFile == page.PrimaryGroup.Slug+".html" {
				renderPreview(w, pageTemplates.Grouped, &page)
				return
			}
		}
		http.NotFound(w, r)
	})
}

func registerPreviewError(mux *http.ServeMux, message string) {
	unavailable := func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, message, http.StatusInternalServerError)
	}
	mux.HandleFunc("GET /preview/{$}", unavailable)
	mux.HandleFunc("GET /preview/digests/{file}", unavailable)
}

func renderPreview(w http.ResponseWriter, page *template.Template, data any) {
	var html bytes.Buffer
	if err := page.Execute(&html, data); err != nil {
		log.Printf("Error rendering preview: %v", err)
		http.Error(w, "Could not render preview", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := html.WriteTo(w); err != nil {
		log.Printf("Error sending preview: %v", err)
	}
}
