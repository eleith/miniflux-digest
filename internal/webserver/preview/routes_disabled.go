//go:build !devpreview

package preview

import "net/http"

func RegisterRoutes(_ *http.ServeMux, _ string) {}
