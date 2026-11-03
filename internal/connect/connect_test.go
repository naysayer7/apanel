package connect

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"--sudo", "-p", "2222", "-i", "key", "-o", "A=1", "-o", "B=2", "--local-port", "8080", "user@host"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.sudo || o.sshPort != "2222" || o.identity != "key" || o.localPort != 8080 || o.destination != "user@host" ||
		!slices.Equal(o.sshOptions, []string{"A=1", "B=2"}) {
		t.Errorf("%+v", o)
	}
	for _, args := range [][]string{{}, {"a", "b"}, {"--unknown", "host"}} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("%q: expected an error", args)
		}
	}
}

func TestGoArch(t *testing.T) {
	for machine, want := range map[string]string{"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"} {
		if got, err := goArch(machine); err != nil || got != want {
			t.Errorf("%s: got %q, %v", machine, got, err)
		}
	}
	if _, err := goArch("riscv64"); err == nil {
		t.Error("riscv64: expected an error")
	}
}

func TestCheckBinary(t *testing.T) {
	// The test binary itself is an executable for this machine
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkBinary(self, runtime.GOARCH); err != nil {
		t.Errorf("own binary: %v", err)
	}
	other := "arm64"
	if runtime.GOARCH == "arm64" {
		other = "amd64"
	}
	if err := checkBinary(self, other); err == nil || !strings.Contains(err.Error(), "GOARCH="+other) {
		t.Errorf("other CPU: %v", err)
	}

	script := filepath.Join(t.TempDir(), "script")
	os.WriteFile(script, []byte("#!/bin/sh\necho hi\n"), 0755)
	if err := checkBinary(script, runtime.GOARCH); err == nil {
		t.Error("a script must be refused")
	}
	if _, err := isDynamic(self); err != nil {
		t.Error(err)
	}
}

func TestIsTerminal(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	if isTerminal(devNull) {
		t.Error("/dev/null is not a terminal")
	}
}

func TestFreePort(t *testing.T) {
	port, err := freePort()
	if err != nil || port <= 0 {
		t.Errorf("got %d, %v", port, err)
	}
}
