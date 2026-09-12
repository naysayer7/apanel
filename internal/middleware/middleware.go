package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/klauspost/compress/gzhttp"
)

type RequestHandler func(http.ResponseWriter, *http.Request)

func GzipMiddleware(next RequestHandler) RequestHandler {
	return gzhttp.GzipHandler(http.HandlerFunc(next)).ServeHTTP
}

func HeadersMiddleware(next RequestHandler, headers http.Header) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		writeHeaders(w, headers)
		next(w, r)
	}
}

func CorsMiddleware(next RequestHandler, headers http.Header) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		writeHeaders(w, headers)
		// Intercept OPTIONS requests and respond with 204 No Content
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func writeHeaders(w http.ResponseWriter, headers http.Header) {
	for key, values := range headers {
		w.Header().Del(key)
		for _, value := range values {
			w.Header().Add(key, value)
		}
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

func PerformanceMiddleware(next RequestHandler) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		duration := time.Since(start)
		if duration > 200*time.Millisecond {
			log.Printf("Warning: Request %s %s took %v", r.Method, r.URL.Path, duration)
		}
	}
}
