package files

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

var (
	ErrExists      = errors.New("already exists")
	ErrNotRegular  = errors.New("only regular files and directories can be downloaded")
	ErrInvalidName = errors.New("invalid file name")
)

// HTTPStatus maps errors of this package to HTTP statuses. Permission errors are 400, not 403:
// the frontend takes 401 and 403 as an expired session.
func HTTPStatus(err error) int {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound
	case errors.Is(err, ErrExists):
		return http.StatusConflict
	case errors.Is(err, fs.ErrPermission), errors.Is(err, ErrNotDir), errors.Is(err, ErrNotRegular),
		errors.Is(err, ErrInvalidName), errors.Is(err, syscall.EISDIR),
		errors.Is(err, ErrProtected), errors.Is(err, ErrMountPoint), errors.Is(err, syscall.ENOTEMPTY),
		errors.Is(err, ErrNotImage):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// Download sends a file, or a directory as a .tar.gz archive. Symlinks are followed.
// Errors are returned before anything is written.
func Download(w http.ResponseWriter, r *http.Request, path string) error {
	path, err := Resolve(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	name := filepath.Base(path)
	if path == "/" {
		name = "root"
	}
	switch {
	case info.Mode().IsRegular():
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		setAttachment(w, name)
		// Handles Range requests, so that interrupted downloads can resume
		http.ServeContent(w, r, name, info.ModTime(), f)
		return nil
	case info.IsDir():
		// Fails early on an unreadable directory, while an error can still be returned
		dir, err := os.Open(path)
		if err != nil {
			return err
		}
		dir.Close()
		setAttachment(w, name+".tar.gz")
		w.Header().Set("Content-Type", "application/gzip")
		if err := writeTarGz(w, path, name); err != nil {
			// Headers are sent, the client sees a truncated download
			log.Printf("Archiving %s failed: %v", path, err)
		}
		return nil
	}
	return fmt.Errorf("%s: %w", path, ErrNotRegular)
}

func setAttachment(w http.ResponseWriter, name string) {
	// Encodes non-ASCII names as RFC 2231 filename*=
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
}

// writeTarGz archives dir under the top directory name. Symlinks are stored as symlinks,
// unreadable entries and special files (devices, FIFOs, sockets) are skipped.
func writeTarGz(w io.Writer, dir, name string) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	skipped := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			skipped++
			if d != nil && d.IsDir() && path != dir {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			skipped++
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		archiveName := filepath.ToSlash(filepath.Join(name, rel))

		var link string
		var file *os.File
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			if link, err = os.Readlink(path); err != nil {
				skipped++
				return nil
			}
		case info.Mode().IsRegular():
			// Opened before the header is written: an unreadable file is skipped, not half written
			if file, err = os.Open(path); err != nil {
				skipped++
				return nil
			}
			defer file.Close()
		case !info.IsDir():
			skipped++
			return nil
		}

		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		header.Name = archiveName
		if info.IsDir() {
			header.Name += "/"
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if file != nil {
			// The size in the header must match, even if the file changes while it's read
			if _, err := io.CopyN(tw, file, header.Size); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if skipped > 0 {
		log.Printf("Archive of %s: skipped %d unreadable or special entries", dir, skipped)
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// Upload saves the files of a multipart request into dir and returns their names. Files are
// streamed to a temporary file next to their target and renamed into place, so that a failed
// upload never leaves a partial file. An existing file is only replaced if overwrite is set,
// keeping its permissions and, when running as root, its owner.
func Upload(r *http.Request, dir string, overwrite bool) ([]string, error) {
	dir, err := Resolve(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s: %w", dir, ErrNotDir)
	}

	reader, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	saved := []string{}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return saved, nil
		}
		if err != nil {
			return saved, err
		}
		if part.FileName() == "" {
			continue
		}
		name, err := saveFile(part, dir, overwrite)
		part.Close()
		if err != nil {
			return saved, err
		}
		saved = append(saved, name)
	}
}

func saveFile(part *multipart.Part, dir string, overwrite bool) (string, error) {
	name := part.FileName()
	if err := ValidateName(name); err != nil {
		return "", err
	}
	target := filepath.Join(dir, name)

	perm := fs.FileMode(0644)
	uid, gid := -1, -1
	if existing, err := os.Lstat(target); err == nil {
		if !overwrite {
			return "", fmt.Errorf("%s: %w", name, ErrExists)
		}
		// Replacing a directory or the target of a symlink would be surprising
		if !existing.Mode().IsRegular() {
			return "", fmt.Errorf("%s exists and is not a regular file: %w", name, ErrExists)
		}
		perm = existing.Mode().Perm()
		if st, ok := existing.Sys().(*syscall.Stat_t); ok && os.Getuid() == 0 {
			uid, gid = int(st.Uid), int(st.Gid)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	tmp, err := os.CreateTemp(dir, "."+name+".upload-*")
	if err != nil {
		// The error names the temporary file, the directory is what the user can act on
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return "", fmt.Errorf("can't write to %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	fail := func(err error) (string, error) {
		tmp.Close()
		os.Remove(tmpName)
		return "", fmt.Errorf("%s: %w", name, err)
	}
	if _, err := io.Copy(tmp, part); err != nil {
		return fail(err)
	}
	if err := tmp.Chmod(perm); err != nil {
		return fail(err)
	}
	if uid >= 0 {
		if err := tmp.Chown(uid, gid); err != nil {
			return fail(err)
		}
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	if overwrite {
		err = os.Rename(tmpName, target)
	} else {
		err = publishNewUpload(tmpName, target)
	}
	if err != nil {
		os.Remove(tmpName)
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return name, nil
}

// Publish the completed upload only if the destination is still free.
func publishNewUpload(tmpName, target string) error {
	err := unix.Renameat2(unix.AT_FDCWD, tmpName, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EOPNOTSUPP) {
		err = os.Link(tmpName, target)
		if err == nil {
			return os.Remove(tmpName)
		}
	}
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	return err
}

// ValidateName accepts plain file names: no directories, no "." or "..".
func ValidateName(name string) error {
	if name == "" || name == "." || name == ".." || len(name) > 255 ||
		strings.ContainsAny(name, "/\x00") {
		return fmt.Errorf("%q: %w", name, ErrInvalidName)
	}
	return nil
}
