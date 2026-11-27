package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	write := func(path string) {
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	exists := func(path string) bool {
		_, err := os.Lstat(path)
		return err == nil
	}
	write(filepath.Join(dir, "file.txt"))
	write(filepath.Join(dir, "tree", "a", "b", "deep.txt"))
	write(filepath.Join(dir, "keep", "important.txt"))
	// Links to keep/: deleting them, alone or inside a tree, must not touch keep/
	os.Symlink(filepath.Join(dir, "keep"), filepath.Join(dir, "link-to-keep"))
	os.Symlink(filepath.Join(dir, "keep"), filepath.Join(dir, "tree", "inner-link"))

	err := Delete([]string{
		filepath.Join(dir, "file.txt"),
		filepath.Join(dir, "tree"),
		filepath.Join(dir, "link-to-keep"),
		filepath.Join(dir, "missing"),
	})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the missing path should be reported: %v", err)
	}
	for _, gone := range []string{"file.txt", "tree", "link-to-keep"} {
		if exists(filepath.Join(dir, gone)) {
			t.Errorf("%s was not deleted", gone)
		}
	}
	if !exists(filepath.Join(dir, "keep", "important.txt")) {
		t.Error("a symlink target was deleted")
	}

	for _, path := range []string{"/", "/usr", "/etc/", "relative", ""} {
		if err := Delete([]string{path}); err == nil {
			t.Errorf("%q: expected an error", path)
		}
	}
	if err := Delete([]string{"/usr"}); !errors.Is(err, ErrProtected) {
		t.Errorf("/usr: %v", err)
	}
}

func TestDeleteStopsAtMountPoints(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"tree/own.txt", "tree/mnt/on-other-disk.txt", "mounted/data.txt"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0755)
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0644)
	}
	// tree/mnt and mounted/ pretend to be distinct mounts on the same filesystem
	original := mountID
	defer func() { mountID = original }()
	mountID = func(dir *os.File) (string, error) {
		name := filepath.Base(dir.Name())
		if name == "mnt" || name == "mounted" {
			return "2", nil
		}
		return "1", nil
	}

	err := Delete([]string{filepath.Join(dir, "tree")})
	if !errors.Is(err, ErrMountPoint) {
		t.Errorf("expected a mount point error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tree", "mnt", "on-other-disk.txt")); err != nil {
		t.Error("a file on another filesystem was deleted")
	}
	if _, err := os.Stat(filepath.Join(dir, "tree", "own.txt")); err == nil {
		t.Error("files on the same filesystem should still be deleted")
	}

	if err := Delete([]string{filepath.Join(dir, "mounted")}); !errors.Is(err, ErrMountPoint) {
		t.Errorf("deleting a mount point itself: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mounted", "data.txt")); err != nil {
		t.Error("the content of a mount point was deleted")
	}
}
