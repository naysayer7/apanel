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

func TestConfigAddress(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		data string
		want string
	}{
		{`{}`, "127.0.0.1:3000"},
		{`{"address":"0.0.0.0:4321"}`, "0.0.0.0:4321"},
		{`{"address":"localhost"}`, ""},
		{`{"address":""}`, ""},
		{`{"address":"127.0.0.1:0"}`, ""},
		{`{"address":"127.0.0.1:65536"}`, ""},
	} {
		if err := os.WriteFile(CONFIG_FILE, []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := readConfig()
		if tc.want == "" {
			if err == nil {
				t.Errorf("accepted invalid config %s", tc.data)
			}
		} else if err != nil || cfg.Address != tc.want {
			t.Errorf("%s: got address %q, error %v; want %q", tc.data, cfg.Address, err, tc.want)
		}
	}
}
