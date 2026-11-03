package middleware

import (
	"apanel/internal/auth"
	"apanel/internal/helpers"
	"net/http"
)

func AuthMiddleware(next RequestHandler) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		// The browser may send several session cookies with different paths (e.g. a stale one
		// from an older version), so any valid one is enough, not only the first
		for _, sessionId := range r.CookiesNamed("sessionId") {
			if auth.CheckSession(sessionId.Value) {
				next(w, r)
				return
			}
		}
		helpers.WriteErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "")
	}
}
