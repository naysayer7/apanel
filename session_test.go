package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestListenUnixPreservesOccupiedPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "socket")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if ln, err := listenUnix(path); err == nil {
		ln.Close()
		t.Fatal("replaced existing file")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "keep" {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
	path += "2"
	first, err := listenUnix(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if ln, err := listenUnix(path); err == nil {
		ln.Close()
		t.Fatal("replaced existing listener")
	}
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}
