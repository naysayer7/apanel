// Package files lists directories and streams files for the file explorer: downloads
// (directories as .tar.gz) and uploads.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type EntryType string

const (
	TypeFile    EntryType = "file"
	TypeDir     EntryType = "dir"
	TypeSymlink EntryType = "symlink"
	// Devices, FIFOs and sockets: listed, but not downloadable
	TypeOther EntryType = "other"
)

type Entry struct {
	Name string    `json:"name"`
	Type EntryType `json:"type"`
	Size int64     `json:"size"`
	// Like ls -l: "drwxr-xr-x", "-rwsr-xr-x"...
	Permissions string `json:"permissions"`
	// Permission bits in octal, with setuid, setgid and sticky: "0755", "4755"
	Mode     string    `json:"mode"`
	UID      int       `json:"uid"`
	GID      int       `json:"gid"`
	User     string    `json:"user"`
	Group    string    `json:"group"`
	Modified time.Time `json:"modified"`
	// For symlinks: where it points, and the type of what it points to (absent when broken)
	Target     string    `json:"target,omitempty"`
	TargetType EntryType `json:"targetType,omitempty"`
}

type Listing struct {
	// Absolute and cleaned
	Path string `json:"path"`
	// Empty for the root
	Parent  string  `json:"parent,omitempty"`
	Entries []Entry `json:"entries"`
}

var ErrNotDir = errors.New("not a directory")

// Resolve turns the requested path into a clean absolute path. An empty path is the home
// directory of the user the panel runs as.
func Resolve(path string) (string, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "/", nil
		}
		return home, nil
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("path %q is not absolute", path)
	}
	return filepath.Clean(path), nil
}

// List lists a directory, directories first, then by name.
func List(path string) (Listing, error) {
	path, err := Resolve(path)
	if err != nil {
		return Listing{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Listing{}, err
	}
	if !info.IsDir() {
		return Listing{}, fmt.Errorf("%s: %w", path, ErrNotDir)
	}
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return Listing{}, err
	}

	listing := Listing{Path: path, Entries: make([]Entry, 0, len(dirEntries))}
	if path != "/" {
		listing.Parent = filepath.Dir(path)
	}
	for _, d := range dirEntries {
		info, err := d.Info()
		if err != nil {
			// Removed since the directory was read
			continue
		}
		listing.Entries = append(listing.Entries, newEntry(filepath.Join(path, d.Name()), info))
	}
	slices.SortFunc(listing.Entries, func(a, b Entry) int {
		if aDir, bDir := a.isDir(), b.isDir(); aDir != bDir {
			if aDir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return listing, nil
}

func (e Entry) isDir() bool {
	return e.Type == TypeDir || (e.Type == TypeSymlink && e.TargetType == TypeDir)
}

func newEntry(path string, info fs.FileInfo) Entry {
	e := Entry{
		Name:        info.Name(),
		Type:        entryType(info.Mode()),
		Size:        info.Size(),
		Permissions: Permissions(info.Mode()),
		Mode:        fmt.Sprintf("%04o", octal(info.Mode())),
		Modified:    info.ModTime(),
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		e.UID, e.GID = int(st.Uid), int(st.Gid)
		e.User, e.Group = lookupUser(e.UID), lookupGroup(e.GID)
	}
	if e.Type == TypeSymlink {
		e.Target, _ = os.Readlink(path)
		if target, err := os.Stat(path); err == nil {
			e.TargetType = entryType(target.Mode())
		}
	}
	if e.Type == TypeDir {
		e.Size = 0
	}
	return e
}

func entryType(mode fs.FileMode) EntryType {
	switch {
	case mode.IsRegular():
		return TypeFile
	case mode.IsDir():
		return TypeDir
	case mode&fs.ModeSymlink != 0:
		return TypeSymlink
	}
	return TypeOther
}

// Permissions formats a mode like ls -l does. Go's FileMode.String uses its own letters
// (e.g. "L" for symlinks, "u" for setuid), unlike ls.
func Permissions(mode fs.FileMode) string {
	var b strings.Builder
	switch {
	case mode.IsDir():
		b.WriteByte('d')
	case mode&fs.ModeSymlink != 0:
		b.WriteByte('l')
	case mode&fs.ModeCharDevice != 0:
		b.WriteByte('c')
	case mode&fs.ModeDevice != 0:
		b.WriteByte('b')
	case mode&fs.ModeNamedPipe != 0:
		b.WriteByte('p')
	case mode&fs.ModeSocket != 0:
		b.WriteByte('s')
	default:
		b.WriteByte('-')
	}

	perm := mode.Perm()
	// Each class: read, write, then execute, which shows the special bit if set
	classes := []struct {
		shift   uint
		special fs.FileMode
		set     byte // special bit with execute
		unset   byte // special bit without execute
	}{
		{6, fs.ModeSetuid, 's', 'S'},
		{3, fs.ModeSetgid, 's', 'S'},
		{0, fs.ModeSticky, 't', 'T'},
	}
	for _, c := range classes {
		bits := perm >> c.shift & 7
		b.WriteByte(pick(bits&4 != 0, 'r', '-'))
		b.WriteByte(pick(bits&2 != 0, 'w', '-'))
		exec := bits&1 != 0
		if mode&c.special != 0 {
			b.WriteByte(pick(exec, c.set, c.unset))
		} else {
			b.WriteByte(pick(exec, 'x', '-'))
		}
	}
	return b.String()
}

// octal returns the permission bits as chmod takes them, setuid/setgid/sticky included.
func octal(mode fs.FileMode) uint32 {
	v := uint32(mode.Perm())
	if mode&fs.ModeSetuid != 0 {
		v |= 0o4000
	}
	if mode&fs.ModeSetgid != 0 {
		v |= 0o2000
	}
	if mode&fs.ModeSticky != 0 {
		v |= 0o1000
	}
	return v
}

func pick(cond bool, yes, no byte) byte {
	if cond {
		return yes
	}
	return no
}

var (
	namesMutex sync.Mutex
	userNames  = make(map[int]string)
	groupNames = make(map[int]string)
)

func lookupUser(uid int) string {
	namesMutex.Lock()
	defer namesMutex.Unlock()
	if name, ok := userNames[uid]; ok {
		return name
	}
	name := strconv.Itoa(uid)
	if u, err := user.LookupId(name); err == nil {
		name = u.Username
	}
	userNames[uid] = name
	return name
}

func lookupGroup(gid int) string {
	namesMutex.Lock()
	defer namesMutex.Unlock()
	if name, ok := groupNames[gid]; ok {
		return name
	}
	name := strconv.Itoa(gid)
	if g, err := user.LookupGroupId(name); err == nil {
		name = g.Name
	}
	groupNames[gid] = name
	return name
}
