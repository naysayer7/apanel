package files

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPermissions(t *testing.T) {
	tests := []struct {
		mode fs.FileMode
		want string
	}{
		{0644, "-rw-r--r--"},
		{fs.ModeDir | 0755, "drwxr-xr-x"},
		{fs.ModeSymlink | 0777, "lrwxrwxrwx"},
		{fs.ModeSetuid | 0755, "-rwsr-xr-x"},
		{fs.ModeSetuid | 0644, "-rwSr--r--"},
		{fs.ModeSetgid | 0750, "-rwxr-s---"},
		{fs.ModeDir | fs.ModeSticky | 0777, "drwxrwxrwt"},
		{fs.ModeDir | fs.ModeSticky | 0770, "drwxrwx--T"},
		{fs.ModeDevice | fs.ModeCharDevice | 0666, "crw-rw-rw-"},
		{fs.ModeDevice | 0660, "brw-rw----"},
		{fs.ModeNamedPipe | 0600, "prw-------"},
		{fs.ModeSocket | 0755, "srwxr-xr-x"},
	}
	for _, tt := range tests {
		if got := Permissions(tt.mode); got != tt.want {
			t.Errorf("%v: got %s, want %s", tt.mode, got, tt.want)
		}
	}
	if got := octal(fs.ModeSetuid | fs.ModeSticky | 0755); got != 0o5755 {
		t.Errorf("octal: got %o", got)
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("hello"), 0640)
	os.Mkdir(filepath.Join(dir, "z-dir"), 0755)
	os.Symlink("z-dir", filepath.Join(dir, "a-link"))
	os.Symlink("missing", filepath.Join(dir, "broken"))

	listing, err := List(dir + "/./")
	if err != nil {
		t.Fatal(err)
	}
	if listing.Path != dir || listing.Parent != filepath.Dir(dir) {
		t.Errorf("path %q, parent %q", listing.Path, listing.Parent)
	}
	var names []string
	for _, e := range listing.Entries {
		names = append(names, e.Name)
	}
	// Directories (and links to them) first
	if want := []string{"a-link", "z-dir", "b.txt", "broken"}; !slices.Equal(names, want) {
		t.Errorf("order: got %v, want %v", names, want)
	}

	byName := map[string]Entry{}
	for _, e := range listing.Entries {
		byName[e.Name] = e
	}
	if f := byName["b.txt"]; f.Type != TypeFile || f.Size != 5 || f.Permissions != "-rw-r-----" || f.Mode != "0640" || f.User == "" {
		t.Errorf("file: %+v", f)
	}
	if l := byName["a-link"]; l.Type != TypeSymlink || l.Target != "z-dir" || l.TargetType != TypeDir {
		t.Errorf("link: %+v", l)
	}
	if b := byName["broken"]; b.Target != "missing" || b.TargetType != "" {
		t.Errorf("broken link: %+v", b)
	}

	if _, err := List(filepath.Join(dir, "b.txt")); !errors.Is(err, ErrNotDir) {
		t.Errorf("listing a file: %v", err)
	}
	if _, err := List("relative/path"); err == nil {
		t.Error("relative paths must be refused")
	}
	if root, err := List("/"); err != nil || root.Parent != "" {
		t.Errorf("root: parent %q, %v", root.Parent, err)
	}
}

func uploadRequest(t *testing.T, files map[string]string) *http.Request {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, content := range files {
		w, err := mw.CreateFormFile("files", name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, content)
	}
	mw.Close()
	r := httptest.NewRequest(http.MethodPost, "/", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r
}

func TestUpload(t *testing.T) {
	dir := t.TempDir()
	saved, err := Upload(uploadRequest(t, map[string]string{"new.txt": "v1"}), dir, false)
	if err != nil || !slices.Equal(saved, []string{"new.txt"}) {
		t.Fatalf("saved %v, %v", saved, err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "new.txt")); string(data) != "v1" {
		t.Errorf("content: %q", data)
	}

	if _, err := Upload(uploadRequest(t, map[string]string{"new.txt": "v2"}), dir, false); !errors.Is(err, ErrExists) {
		t.Errorf("existing file without overwrite: %v", err)
	}

	os.Chmod(filepath.Join(dir, "new.txt"), 0600)
	if _, err := Upload(uploadRequest(t, map[string]string{"new.txt": "v2"}), dir, true); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(filepath.Join(dir, "new.txt"))
	data, _ := os.ReadFile(filepath.Join(dir, "new.txt"))
	if string(data) != "v2" || info.Mode().Perm() != 0600 {
		t.Errorf("overwrite: %q, mode %v", data, info.Mode())
	}

	if _, err := Upload(uploadRequest(t, map[string]string{"..": "x"}), dir, true); !errors.Is(err, ErrInvalidName) {
		t.Errorf(`"..": %v`, err)
	}
	// multipart strips directories from file names: "a/b" lands in dir as "b", never in a subdirectory
	if saved, err := Upload(uploadRequest(t, map[string]string{"a/b": "x"}), dir, false); err != nil || !slices.Equal(saved, []string{"b"}) {
		t.Errorf(`"a/b": saved %v, %v`, saved, err)
	}
	for _, name := range []string{"", ".", "..", "a/b", "a\x00b", strings.Repeat("x", 256)} {
		if err := ValidateName(name); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ValidateName(%q): %v", name, err)
		}
	}
	os.Mkdir(filepath.Join(dir, "sub"), 0755)
	if _, err := Upload(uploadRequest(t, map[string]string{"sub": "x"}), dir, true); !errors.Is(err, ErrExists) {
		t.Errorf("replacing a directory: %v", err)
	}

	// No temporary files are left behind
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".upload-") {
			t.Errorf("left over: %s", e.Name())
		}
	}
}

func TestWriteTarGz(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub", "empty"), 0755)
	os.WriteFile(filepath.Join(dir, "sub", "file.txt"), []byte("content"), 0644)
	os.Symlink("sub/file.txt", filepath.Join(dir, "link"))

	var buf bytes.Buffer
	if err := writeTarGz(&buf, dir, "top"); err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	got := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(tr)
		got[h.Name] = string(data) + h.Linkname
	}
	want := map[string]string{
		"top/": "", "top/sub/": "", "top/sub/empty/": "",
		"top/sub/file.txt": "content", "top/link": "sub/file.txt",
	}
	for name, content := range want {
		if got[name] != content {
			t.Errorf("%s: got %q, want %q (archive: %v)", name, got[name], content, got)
		}
	}
}

func TestDownloadRefusesSpecialFiles(t *testing.T) {
	w := httptest.NewRecorder()
	err := Download(w, httptest.NewRequest(http.MethodGet, "/", nil), os.DevNull)
	if !errors.Is(err, ErrNotRegular) || HTTPStatus(err) != http.StatusBadRequest {
		t.Errorf("%v", err)
	}
	if HTTPStatus(fs.ErrPermission) == http.StatusForbidden {
		t.Error("403 would log the user out")
	}
}

func TestPublishNewUploadAfterCompetingWrite(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "document")
	tmp := filepath.Join(dir, "upload")
	if err := os.WriteFile(tmp, []byte("pending"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("winner"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publishNewUpload(tmp, target); !errors.Is(err, ErrExists) {
		t.Fatalf("expected conflict, got %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "winner" {
		t.Fatalf("winning upload changed: %q, %v", data, err)
	}
}
