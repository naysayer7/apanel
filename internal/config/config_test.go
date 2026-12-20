package config

import (
	"os"
	"testing"
)

func TestUnloadedConfigCannotBeSaved(t *testing.T) {
	t.Chdir(t.TempDir())
	const original = `{"password":"existing"}`
	if err := os.WriteFile(CONFIG_FILE, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SetPassword(""); err == nil {
		t.Fatal("set password in temporary session")
	}
	if err := SetAutoUpdate(true); err == nil {
		t.Fatal("updated unloaded config")
	}
	data, err := os.ReadFile(CONFIG_FILE)
	if err != nil || string(data) != original {
		t.Fatalf("config changed: %q, %v", data, err)
	}
	if err := Parse(); err == nil {
		t.Fatal("accepted invalid password hash")
	}
}
