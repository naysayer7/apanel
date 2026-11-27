package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
	"syscall"
)

var (
	ErrProtected  = errors.New("protected path")
	ErrMountPoint = errors.New("is on another filesystem, not deleted")
)

func deviceOf(info fs.FileInfo) uint64 {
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

	parentFD, err := unix.Open(filepath.Dir(path), unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return &os.PathError{Op: "open", Path: path, Err: err}
	}
	parent := os.NewFile(uintptr(parentFD), filepath.Dir(path))
	defer parent.Close()
	return removeEntry(parent, filepath.Base(path))
}

// Read the mount ID of the opened directory, including on kernels predating STATX_MNT_ID.
var mountID = func(dir *os.File) (string, error) {
	data, err := os.ReadFile("/proc/self/fdinfo/" + strconv.FormatUint(uint64(dir.Fd()), 10))
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if id, ok := strings.CutPrefix(line, "mnt_id:"); ok {
			return strings.TrimSpace(id), nil
		}
	}
	return "", fmt.Errorf("missing mount ID for %s", dir.Name())
}

func removeEntry(parent *os.File, name string) error {
	path := filepath.Join(parent.Name(), name)
	parentFD := int(parent.Fd())
	// unlinkat removes regular entries and symlinks without following them.
	err := unix.Unlinkat(parentFD, name, 0)
	if !errors.Is(err, unix.EISDIR) {
		if err != nil {
			return &os.PathError{Op: "unlink", Path: path, Err: err}
		}
		return nil
	}

	fd, err := unix.Openat(parentFD, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return &os.PathError{Op: "open", Path: path, Err: err}
	}
	dir := os.NewFile(uintptr(fd), path)
	defer dir.Close()
	parentMount, err := mountID(parent)
	if err != nil {
		return err
	}
	dirMount, err := mountID(dir)
	if err != nil {
		return err
	}
	if dirMount != parentMount {
		return fmt.Errorf("%s: %w", path, ErrMountPoint)
	}

	names, err := dir.Readdirnames(-1)
	if err != nil {
		return err
	}
	var errs []error
	for _, child := range names {
		if err := removeEntry(dir, child); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if err := unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR); err != nil {
		return &os.PathError{Op: "rmdir", Path: path, Err: err}
	}
	return nil
}
