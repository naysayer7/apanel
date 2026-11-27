package auth

import (
	"testing"
	"time"
)

func TestSessionExpiry(t *testing.T) {
	expired := Session{LoggedInAt: time.Now().Unix() - SessionMaxAge}
	sessions["old"] = expired
	if CheckSession("old") {
		t.Fatal("accepted expired session")
	}
	sessions["abandoned"] = expired
	SetLoginToken("one-time")
	id := AuthenticateToken("one-time")
	if !CheckSession(id) {
		t.Fatal("new session rejected")
	}
	if _, ok := sessions["abandoned"]; ok {
		t.Fatal("expired session retained after login")
	}
}
