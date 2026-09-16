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

/*
Don't forget to add the OPTIONS route for preflight requests if you use this for CORS!
For example, if you have "/api/*" routes, you should also add "OPTIONS /api/" with a handler
that responds with 204 No Content and cors headers.
*/
func HeadersMiddleware(next RequestHandler, headers http.Header) RequestHandler {
	return func(w http.ResponseWriter, r *http.Request) {
		writeHeaders(w, headers)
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
