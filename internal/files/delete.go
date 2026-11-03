package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var (
	ErrProtected  = errors.New("protected path")
	ErrMountPoint = errors.New("is on another filesystem, not deleted")
)

// deviceOf returns the device of a file. A variable so that tests can simulate mount points.
var deviceOf = func(info fs.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Dev
	}
	return 0
}

// Delete deletes files and directories, directories with everything inside. All paths are
// tried, the errors are joined. Symlinks are deleted, never followed.
func Delete(paths []string) error {
	var errs []error
	for _, path := range paths {
		if err := deletePath(path); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func deletePath(path string) error {
	if path == "" {
		return fmt.Errorf("empty path: %w", ErrInvalidName)
	}
	path, err := Resolve(path)
	if err != nil {
		return err
	}
	// "/" and its direct children (/usr, /etc, /home...): deleting them would break the system,
	// and no panel workflow needs it
	if path == "/" || !strings.Contains(strings.TrimPrefix(path, "/"), "/") {
		return fmt.Errorf("%s: %w", path, ErrProtected)
	}

	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return os.Remove(path)
	}
	// Deleting a mount point would wipe the mounted filesystem
	parent, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return err
	}
	if deviceOf(info) != deviceOf(parent) {
		return fmt.Errorf("%s %w", path, ErrMountPoint)
	}
	return removeTree(path, deviceOf(info))
}

// removeTree deletes a directory recursively without leaving its filesystem, like
// rm --one-file-system: a mounted disk or bind mount inside is kept with its content, and
// so are the directories containing it. Symlinks are deleted, not followed.
func removeTree(dir string, device uint64) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		info, err := os.Lstat(path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
			continue
		}
		if !info.IsDir() {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
			continue
		}
		if deviceOf(info) != device {
			errs = append(errs, fmt.Errorf("%s %w", path, ErrMountPoint))
			continue
		}
		if err := removeTree(path, device); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return os.Remove(dir)
}
