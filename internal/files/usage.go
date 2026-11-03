package files

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// Usage is the disk usage of a directory tree, counted like du -x.
type Usage struct {
	// Bytes of allocated blocks, what du shows
	Size int64 `json:"size"`
	// Sum of the file sizes, du --apparent-size
	ApparentSize int64 `json:"apparentSize"`
	Files        int64 `json:"files"`
	Dirs         int64 `json:"dirs"`
	// Entries that couldn't be read: the sizes are lower bounds
	Skipped int64 `json:"skipped"`
	// Mounted filesystems inside, not entered
	Mounts int64 `json:"mounts"`
}

type UsageReport struct {
	Path string `json:"path"`
	Usage
	// Usage of each direct subdirectory, like du -d 1
	Children map[string]Usage `json:"children"`
}

func (u *Usage) add(o Usage) {
	u.Size += o.Size
	u.ApparentSize += o.ApparentSize
	u.Files += o.Files
	u.Dirs += o.Dirs
	u.Skipped += o.Skipped
	u.Mounts += o.Mounts
}

type inode struct {
	dev, ino uint64
}

// usageWalk walks one directory tree. Hard-linked files are counted once, symlinks are counted
// as themselves and not followed, mounted filesystems aren't entered.
type usageWalk struct {
	ctx    context.Context
	device uint64
	seen   map[inode]bool
}

// DiskUsage measures a directory and each of its direct subdirectories. It stops with the
// context's error when ctx is cancelled, e.g. when the client leaves.
func DiskUsage(ctx context.Context, path string) (UsageReport, error) {
	path, err := Resolve(path)
	if err != nil {
		return UsageReport{}, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return UsageReport{}, err
	}
	if !info.IsDir() {
		return UsageReport{}, fmt.Errorf("%s: %w", path, ErrNotDir)
	}

	w := &usageWalk{ctx: ctx, device: deviceOf(info), seen: make(map[inode]bool)}
	report := UsageReport{Path: path, Children: make(map[string]Usage)}
	report.Dirs = 1
	report.Size = blocks(info)

	entries, err := os.ReadDir(path)
	if err != nil {
		return UsageReport{}, err
	}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return UsageReport{}, err
		}
		child := filepath.Join(path, e.Name())
		usage, err := w.measure(child)
		if err != nil {
			return UsageReport{}, err
		}
		if e.IsDir() {
			report.Children[e.Name()] = usage
		}
		report.add(usage)
	}
	return report, nil
}

// measure returns the usage of a path and, for a directory, everything inside.
// Only cancellation is returned as an error, unreadable entries are counted as skipped.
func (w *usageWalk) measure(path string) (Usage, error) {
	if err := w.ctx.Err(); err != nil {
		return Usage{}, err
	}
	var u Usage
	info, err := os.Lstat(path)
	if err != nil {
		u.Skipped++
		return u, nil
	}

	if !info.IsDir() {
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
			key := inode{st.Dev, st.Ino}
			if w.seen[key] {
				return u, nil
			}
			w.seen[key] = true
		}
		u.Files = 1
		u.Size = blocks(info)
		u.ApparentSize = info.Size()
		return u, nil
	}

	if deviceOf(info) != w.device {
		u.Mounts = 1
		return u, nil
	}
	u.Dirs = 1
	u.Size = blocks(info)
	entries, err := os.ReadDir(path)
	if err != nil {
		u.Skipped++
		return u, nil
	}
	for _, e := range entries {
		child, err := w.measure(filepath.Join(path, e.Name()))
		if err != nil {
			return Usage{}, err
		}
		u.add(child)
	}
	return u, nil
}

// blocks returns the allocated size of a file: st_blocks is in 512-byte units, like du counts.
func blocks(info fs.FileInfo) int64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Blocks * 512
	}
	return info.Size()
}
