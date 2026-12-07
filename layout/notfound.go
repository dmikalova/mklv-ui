package layout

import (
	"log/slog"
	"net/http"
)

// NotFoundHandler serves the 404 page of the site in the page shell, with
// the status 404. Route the paths that no other route takes to it:
//
//	mux.Handle("GET /", layout.NotFoundHandler(site))
//
// The page has the frame of Site.NotFoundPage, such as the search bar of
// the site. A GET pattern also takes HEAD requests.
func NotFoundHandler(s *Site) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotFound)

		var page Page
		if s.NotFoundPage != nil {
			page = s.NotFoundPage(r)
		}

		page.Title, page.FullTitle, page.NoIndex, page.Path = "Page not found", "", true, ""
		if err := notFoundPage(s, page).Render(r.Context(), w); err != nil {
			slog.Warn("render the 404 page", "error", err)
		}
	})
}
