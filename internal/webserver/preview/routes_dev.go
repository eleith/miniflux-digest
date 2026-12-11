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
	registerThemeGallery(mux)

	digest, err := loadFixture(fixtureYAML)
	if err != nil {
		log.Printf("Error loading preview fixture: %v", err)
		mux.HandleFunc("GET /preview/", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Invalid preview fixture; see the server log", http.StatusInternalServerError)
		})
		return
	}
	pageTemplates, err := templates.NewDigestTemplates(themeID)
	if err != nil {
		log.Printf("Error initializing preview templates: %v", err)
		mux.HandleFunc("GET /preview/", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Could not initialize preview templates; see the server log", http.StatusInternalServerError)
		})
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

func registerThemeGallery(mux *http.ServeMux) {
	var html bytes.Buffer
	err := renderThemeGallery(&html)
	if err != nil {
		log.Printf("Error rendering theme gallery: %v", err)
	}
	mux.HandleFunc("GET /preview/themes", func(w http.ResponseWriter, _ *http.Request) {
		if err != nil {
			http.Error(w, "Could not render theme gallery", http.StatusInternalServerError)
			return
		}
		writePreview(w, html.Bytes())
	})
}

func renderPreview(w http.ResponseWriter, page *template.Template, data any) {
	var html bytes.Buffer
	if err := page.Execute(&html, data); err != nil {
		log.Printf("Error rendering preview: %v", err)
		http.Error(w, "Could not render preview", http.StatusInternalServerError)
		return
	}
	writePreview(w, html.Bytes())
}

func writePreview(w http.ResponseWriter, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(html); err != nil {
		log.Printf("Error sending preview: %v", err)
	}
}
