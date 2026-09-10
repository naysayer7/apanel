package middleware

import (
	"net/http"
)

type RequestHandler func(http.ResponseWriter, *http.Request)

func HeadersMiddleware(next RequestHandler, headers http.Header) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		for key, values := range headers {
			for _, value := range values {
				w.Header().Set(key, value)
			}
		}
		next(w, r)
	}
}

func AuthMiddleware(next RequestHandler) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		if true {
			next(w, r)
		} else {
			http.Error(w, "Unauthorized", http.StatusForbidden)
		}
	}
}
