// Package routers assembles the HTTP handler.
package routers

import (
	"net/http"

	"github.com/pxc1984/digital-diary/backend/models/db"
	v1 "github.com/pxc1984/digital-diary/backend/routers/api/v1"
	mcprouter "github.com/pxc1984/digital-diary/backend/routers/mcp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NormalRoutes returns the full application handler.
func NormalRoutes() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Recoverer)
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := db.GetEngine(r.Context()).Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"database unavailable"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	})
	router.Mount("/api/v1", v1.Routes())
	router.Handle("/mcp", mcprouter.NewHandler())
	return router
}
