package middleware

import (
	"apanel/internal/auth"
	"apanel/internal/helpers"
	"net/http"
)

func AuthMiddleware(next RequestHandler) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionId, err := r.Cookie("sessionId")
		if err == nil && auth.CheckSession(sessionId.Value) {
			next(w, r)
		} else {
			helpers.WriteErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "")
		}
	}
}
