package main

import (
	"apanel/internal/auth"
	"apanel/internal/config"
	"testing"
)

func TestSetPasswordCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, password := range []string{"", " new password "} {
		if err := setPassword([]string{password}); err != nil {
			t.Fatal(err)
		}
		if err := config.Parse(); err != nil {
			t.Fatal(err)
		}
		if auth.Authenticate(password) == "" {
			t.Fatal("could not log in with saved password")
		}
	}
}
