package handlers

import (
	"apanel/internal/auth"
	"apanel/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPasswordChange(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := config.ResetPassword("before"); err != nil {
		t.Fatal(err)
	}
	if err := config.SetAutoUpdate(true); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterApiHandlers(mux)
	post := func(path, body, session string, want int) {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "sessionId", Value: session})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d (%s), want %d", path, w.Code, w.Body, want)
		}
	}
	const path = "/api/auth/password"
	const blank = `{"password":""}`
	id := auth.Authenticate("before")
	post(path, blank, "", 401)
	post(path, `{}`, id, 400)
	post(path, `{"password":null}`, id, 400)
	post(path, blank, id, 204)
	if auth.CheckSession(id) || auth.Authenticate("before") != "" {
		t.Fatal("previous credentials still valid")
	}
	post("/api/auth", `{}`, "", 400)
	post("/api/auth", blank, "", 200)
	if err := config.Parse(); err != nil {
		t.Fatal(err)
	}
	if !config.AutoUpdate() || auth.Authenticate("") == "" {
		t.Fatal("settings did not survive reload")
	}
}
