package files

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// du runs du -x in bytes and returns the sizes by path
func du(t *testing.T, args ...string) map[string]int64 {
	out, _ := exec.Command("du", append([]string{"-x", "-B1"}, args...)...).Output()
	sizes := map[string]int64{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		size, path, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		n, _ := strconv.ParseInt(size, 10, 64)
		sizes[path] = n
	}
	return sizes
}

func TestDiskUsageMatchesDu(t *testing.T) {
	if _, err := exec.LookPath("du"); err != nil {
		t.Skip("du is not installed")
	}
	dir := t.TempDir()
	outside := t.TempDir()
	write := func(path string, size int) {
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, make([]byte, size), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "top.bin"), 5000)
	write(filepath.Join(dir, "a", "one.bin"), 100_000)
	write(filepath.Join(dir, "a", "deep", "two.bin"), 3000)
	write(filepath.Join(dir, "b", "linked.bin"), 200_000)
	// A hard link to the same data is counted once
	os.Link(filepath.Join(dir, "b", "linked.bin"), filepath.Join(dir, "a", "hardlink.bin"))
	// A sparse file is large but takes almost no blocks
	sparse, _ := os.Create(filepath.Join(dir, "b", "sparse.img"))
	sparse.Truncate(10 << 20)
	sparse.Close()
	// A symlink to a big file elsewhere counts as the link, not the target
	write(filepath.Join(outside, "big.bin"), 1<<20)
	os.Symlink(filepath.Join(outside, "big.bin"), filepath.Join(dir, "c-link"))
	os.MkdirAll(filepath.Join(dir, "locked", "inner"), 0755)
	write(filepath.Join(dir, "locked", "inner", "hidden.bin"), 50_000)
	os.Chmod(filepath.Join(dir, "locked"), 0)
	defer os.Chmod(filepath.Join(dir, "locked"), 0755)

	report, err := DiskUsage(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	total := du(t, "-s", dir)
	if report.Size != total[dir] {
		t.Errorf("total: got %d, du says %d", report.Size, total[dir])
	}
	children := du(t, "--max-depth=1", dir)
	if got, want := report.Children["locked"].Size, children[filepath.Join(dir, "locked")]; got != want {
		t.Errorf("locked: got %d, du says %d", got, want)
	}
	// The hard-linked file counts once, in whichever of a and b is walked first: du walks in
	// on-disk order, DiskUsage by name, so only their sum is comparable
	got := report.Children["a"].Size + report.Children["b"].Size
	want := children[filepath.Join(dir, "a")] + children[filepath.Join(dir, "b")]
	if got != want {
		t.Errorf("a + b: got %d, du says %d", got, want)
	}
	if _, ok := report.Children["c-link"]; ok {
		t.Error("a symlink is not a subdirectory")
	}
	// top, one, two, linked (its hard link isn't counted again), sparse, c-link; hidden.bin is unreadable
	if report.Files != 6 || report.Dirs != 5 {
		t.Errorf("counted %d files and %d dirs, want 6 and 5", report.Files, report.Dirs)
	}
	// Root reads everything: the locked directory is only skipped for other users
	if os.Getuid() != 0 && report.Children["locked"].Skipped != 1 {
		t.Errorf("locked: %+v", report.Children["locked"])
	}
	if report.ApparentSize < 10<<20 {
		t.Errorf("apparent size should include the sparse file: %d", report.ApparentSize)
	}
}

func TestDiskUsageCancelled(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := DiskUsage(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	if _, err := DiskUsage(context.Background(), filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a missing directory")
	}
}
