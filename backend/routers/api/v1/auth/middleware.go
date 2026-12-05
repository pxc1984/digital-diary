package auth

import (
	"net/http"
	"strings"

	auth_service "github.com/pxc1984/digital-diary/backend/services/auth"
	api_context "github.com/pxc1984/digital-diary/backend/services/context"
)

// RequireUser authenticates a Bearer JWT before calling the next handler.
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			api_context.Handler(func(ctx *api_context.Context) {
				ctx.Error(http.StatusUnauthorized, "unauthorized")
			}).ServeHTTP(w, r)
			return
		}
		userID, err := auth_service.ParseToken(parts[1])
		if err != nil {
			api_context.Handler(func(ctx *api_context.Context) {
				ctx.Error(http.StatusUnauthorized, "unauthorized")
			}).ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, api_context.WithUserID(r, userID))
	})
}
