package middleware

import (
	"apanel/internal/auth"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthMiddlewareAcceptsAnyValidCookie(t *testing.T) {
	auth.SetLoginToken("test-token")
	valid := auth.AuthenticateToken("test-token")
	handler := AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {})

	tests := []struct {
		cookie string
		want   int
	}{
		{"sessionId=" + valid, http.StatusOK},
		// A stale cookie of an older path comes first, as browsers sort by path length
		{"sessionId=stale; sessionId=" + valid, http.StatusOK},
		{"sessionId=stale", http.StatusUnauthorized},
		{"", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodGet, "/api/processes", nil)
		if tt.cookie != "" {
			r.Header.Set("Cookie", tt.cookie)
		}
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != tt.want {
			t.Errorf("Cookie %q: got %d, want %d", tt.cookie, w.Code, tt.want)
		}
	}
}
