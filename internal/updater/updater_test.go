package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"v1.2.3", "v1.2.3", 0},
		{"v1.2.4", "v1.2.3", 1},
		{"v1.10.0", "v1.9.9", 1},
		{"v2.0.0", "v1.99.99", 1},
		{"v1.2.3", "v1.3.0", -1},
		{"v1.2.3", "v1.2.3-rc1", 1},
		{"v1.2.3-rc2", "v1.2.3-rc1", 1},
		{"1.2.3", "v1.2.3", 0},
	}
	for _, tt := range tests {
		if got := compareVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestFindSum(t *testing.T) {
	sums := []byte("aaaa  apanel_linux_arm64.tar.gz\nBBBB *apanel_linux_amd64.tar.gz\n")
	if got, err := findSum(sums, "apanel_linux_amd64.tar.gz"); err != nil || got != "bbbb" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := findSum(sums, "apanel_linux_386.tar.gz"); err == nil {
		t.Error("expected an error for a missing checksum")
	}
}

type entry struct {
	name     string
	typeflag byte
	body     string
}

func makeArchive(t *testing.T, entries []entry) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		header := &tar.Header{Name: e.name, Typeflag: e.typeflag, Mode: 0755, Size: int64(len(e.body))}
		if e.typeflag == tar.TypeSymlink {
			header.Linkname, header.Size = "/etc/passwd", 0
		}
		if err := tw.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(e.body))
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	dir := t.TempDir()
	archive := makeArchive(t, []entry{
		{"apanel/", tar.TypeDir, ""},
		{"apanel/apanel", tar.TypeReg, "binary"},
		{"apanel/public/index.html", tar.TypeReg, "<html>"},
	})
	if err := extract(archive, dir); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "apanel/public/index.html")); string(data) != "<html>" {
		t.Errorf("index.html: %q", data)
	}

	for _, bad := range []entry{
		{"../evil", tar.TypeReg, "x"},
		{"apanel/../../evil", tar.TypeReg, "x"},
		{"/etc/evil", tar.TypeReg, "x"},
		{"apanel/link", tar.TypeSymlink, ""},
	} {
		if err := extract(makeArchive(t, []entry{bad}), t.TempDir()); err == nil {
			t.Errorf("%q: expected an error", bad.name)
		}
	}
}

func TestInstall(t *testing.T) {
	dir := t.TempDir()
	write := func(path, content string) {
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte(content), 0755); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		data, _ := os.ReadFile(path)
		return string(data)
	}
	exe, public := filepath.Join(dir, "apanel"), filepath.Join(dir, "public")
	write(exe, "old binary")
	write(filepath.Join(public, "index.html"), "old index")
	write(filepath.Join(public, "stale.js"), "old asset")
	newExe, newPublic := filepath.Join(dir, "staging/apanel"), filepath.Join(dir, "staging/public")
	write(newExe, "new binary")
	write(filepath.Join(newPublic, "index.html"), "new index")

	if err := install(exe, newExe, public, newPublic); err != nil {
		t.Fatal(err)
	}
	if read(exe) != "new binary" || read(filepath.Join(public, "index.html")) != "new index" {
		t.Error("not installed")
	}
	if _, err := os.Stat(filepath.Join(public, "stale.js")); err == nil {
		t.Error("old assets left in public")
	}
	if _, err := os.Stat(public + ".old"); err == nil {
		t.Error("public.old left behind")
	}

	// A missing new binary must leave the installed files untouched
	write(filepath.Join(newPublic, "index.html"), "newer index")
	if err := install(exe, filepath.Join(dir, "staging/missing"), public, newPublic); err == nil {
		t.Fatal("expected an error")
	}
	if read(exe) != "new binary" || read(filepath.Join(public, "index.html")) != "new index" {
		t.Errorf("not rolled back: %q, %q", read(exe), read(filepath.Join(public, "index.html")))
	}
}
