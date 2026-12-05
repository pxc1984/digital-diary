// Package v1 registers the /api/v1 routes.
package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pxc1984/digital-diary/backend/routers/api/v1/auth"
	"github.com/pxc1984/digital-diary/backend/routers/api/v1/state"
	"github.com/pxc1984/digital-diary/backend/services/context"
)

// Routes returns the router mounted at /api/v1.
func Routes() http.Handler {
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/auth/register", context.Handler(auth.Register))
	router.Method(http.MethodPost, "/auth/login", context.Handler(auth.Login))
	router.With(auth.RequireUser).Method(http.MethodGet, "/state", context.Handler(state.Get))
	router.With(auth.RequireUser).Method(http.MethodPut, "/state", context.Handler(state.Put))
	return router
}
