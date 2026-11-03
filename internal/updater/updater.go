// Package updater updates the panel to the latest GitHub release: it replaces the binary
// and the public directory, then restarts the process in place.
package updater

import (
	"apanel/internal/version"
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Where releases come from. Variables, so that forks can set them at build time:
//
//	go build -ldflags "-X apanel/internal/updater.Repository=someone/apanel"
var (
	Repository = "naysayer7/apanel"
	APIBaseURL = "https://api.github.com"
)

const (
	sumsAsset = "SHA256SUMS"
	// Top directory of the release archive, like build.sh makes it
	archiveRoot = "apanel"

	checkCacheTime  = 1 * time.Hour
	maxDownloadSize = 200 << 20
)

type Release struct {
	Version     string    `json:"version"`
	Notes       string    `json:"notes"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"publishedAt"`
	assets      map[string]string
}

type Status struct {
	Current string `json:"current"`
	// Absent until the first successful check
	Latest          *Release `json:"latest,omitempty"`
	UpdateAvailable bool     `json:"updateAvailable"`
	// Why the panel can't update itself, if it can't
	CannotUpdate string    `json:"cannotUpdate,omitempty"`
	CheckedAt    time.Time `json:"checkedAt,omitzero"`
	CheckError   string    `json:"checkError,omitempty"`
}

var (
	mutex     sync.Mutex
	latest    *Release
	checkedAt time.Time
	checkErr  error
	// Held while an update is being applied
	applying       sync.Mutex
	disabledReason string
	client         = &http.Client{Timeout: 5 * time.Minute}
)

// GetStatus returns the update status, checking GitHub if the last check is older than an hour or force is set.
func GetStatus(ctx context.Context, force bool) Status {
	mutex.Lock()
	defer mutex.Unlock()
	if disabledReason != "" {
		return Status{Current: version.Version, CannotUpdate: disabledReason}
	}
	if force || time.Since(checkedAt) > checkCacheTime {
		release, err := fetchLatest(ctx)
		checkedAt = time.Now()
		checkErr = err
		if err == nil {
			latest = release
		}
	}

	status := Status{Current: version.Version, Latest: latest, CheckedAt: checkedAt}
	if checkErr != nil {
		status.CheckError = checkErr.Error()
	}
	if latest != nil {
		status.UpdateAvailable = version.Version == version.Dev || compareVersions(latest.Version, version.Version) > 0
	}
	if err := canUpdate(); err != nil {
		status.CannotUpdate = err.Error()
	}
	return status
}

// Disable prevents updates, giving the reason to show instead.
func Disable(reason string) {
	mutex.Lock()
	defer mutex.Unlock()
	disabledReason = reason
}

func canUpdate() error {
	if disabledReason != "" {
		return errors.New(disabledReason)
	}
	if version.Version == version.Dev {
		return errors.New("This is a development build, update it from the sources")
	}
	if runtime.GOOS != "linux" {
		return fmt.Errorf("Releases are only built for Linux")
	}
	return nil
}

func fetchLatest(ctx context.Context) (*Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	latestURL := APIBaseURL + "/repos/" + Repository + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "apanel/"+version.Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("No releases published yet")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub responded %s", resp.Status)
	}

	var body struct {
		TagName     string    `json:"tag_name"`
		Body        string    `json:"body"`
		HTMLURL     string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
		Assets      []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	release := &Release{
		Version:     body.TagName,
		Notes:       body.Body,
		URL:         body.HTMLURL,
		PublishedAt: body.PublishedAt,
		assets:      make(map[string]string),
	}
	for _, a := range body.Assets {
		release.assets[a.Name] = a.URL
	}
	return release, nil
}

func archiveName() string {
	return fmt.Sprintf("apanel_linux_%s.tar.gz", runtime.GOARCH)
}

// Apply installs the latest release over the running one. publicDir is the directory the
// static files are served from. On success the caller should call Restart.
func Apply(ctx context.Context, publicDir string) error {
	if !applying.TryLock() {
		return errors.New("An update is already in progress")
	}
	defer applying.Unlock()

	status := GetStatus(ctx, true)
	if status.CannotUpdate != "" {
		return errors.New(status.CannotUpdate)
	}
	if status.Latest == nil {
		return fmt.Errorf("Failed to check for updates: %s", status.CheckError)
	}
	if !status.UpdateAvailable {
		return errors.New("Already up to date")
	}
	release := status.Latest

	archiveURL, ok := release.assets[archiveName()]
	if !ok {
		return fmt.Errorf("Release %s has no %s", release.Version, archiveName())
	}
	sumsURL, ok := release.assets[sumsAsset]
	if !ok {
		return fmt.Errorf("Release %s has no %s", release.Version, sumsAsset)
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	if publicDir, err = filepath.Abs(publicDir); err != nil {
		return err
	}

	// Staged next to the binary, so that it can be moved in place with an atomic rename
	staging, err := os.MkdirTemp(filepath.Dir(exe), ".apanel-update-")
	if err != nil {
		return fmt.Errorf("The install directory isn't writable: %w", err)
	}
	defer os.RemoveAll(staging)

	log.Printf("Updating from %s to %s", version.Version, release.Version)
	sums, err := download(ctx, sumsURL)
	if err != nil {
		return fmt.Errorf("Failed to download %s: %w", sumsAsset, err)
	}
	want, err := findSum(sums, archiveName())
	if err != nil {
		return err
	}
	archive, err := download(ctx, archiveURL)
	if err != nil {
		return fmt.Errorf("Failed to download %s: %w", archiveName(), err)
	}
	got := sha256.Sum256(archive)
	if hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("Checksum mismatch for %s", archiveName())
	}
	if err := extract(archive, staging); err != nil {
		return fmt.Errorf("Failed to extract %s: %w", archiveName(), err)
	}

	newExe := filepath.Join(staging, archiveRoot, "apanel")
	newPublic := filepath.Join(staging, archiveRoot, "public")
	if err := checkBinary(ctx, newExe, release.Version); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(newPublic, "index.html")); err != nil {
		return fmt.Errorf("The release has no public/index.html")
	}

	return install(exe, newExe, publicDir, newPublic)
}

// install swaps the public directory, then the binary, restoring the old public directory
// if the binary can't be replaced. The running process keeps the old binary open.
func install(exe, newExe, publicDir, newPublic string) error {
	oldPublic := publicDir + ".old"
	os.RemoveAll(oldPublic)
	hadPublic := true
	if err := os.Rename(publicDir, oldPublic); errors.Is(err, os.ErrNotExist) {
		hadPublic = false
	} else if err != nil {
		return fmt.Errorf("Failed to move the old public directory: %w", err)
	}
	if err := os.Rename(newPublic, publicDir); err != nil {
		if hadPublic {
			os.Rename(oldPublic, publicDir)
		}
		if errors.Is(err, syscall.EXDEV) {
			return fmt.Errorf("The public directory %s must be on the same filesystem as the binary", publicDir)
		}
		return fmt.Errorf("Failed to install the public directory: %w", err)
	}
	if err := os.Rename(newExe, exe); err != nil {
		os.RemoveAll(publicDir)
		if hadPublic {
			os.Rename(oldPublic, publicDir)
		}
		return fmt.Errorf("Failed to replace the binary: %w", err)
	}
	os.RemoveAll(oldPublic)
	return nil
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "apanel/"+version.Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server responded %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownloadSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxDownloadSize {
		return nil, errors.New("file is too large")
	}
	return data, nil
}

// findSum finds the checksum of name in a sha256sum output: "<hex>  <name>" lines.
func findSum(sums []byte, name string) (string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(sums))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("%s has no checksum for %s", sumsAsset, name)
}

// extract unpacks a .tar.gz into dir. Only regular files and directories inside dir are accepted.
func extract(archive []byte, dir string) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(header.Name)
		if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") {
			return fmt.Errorf("unsafe path %q", header.Name)
		}
		target := filepath.Join(dir, name)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode)&0755)
			if err != nil {
				return err
			}
			_, err = io.Copy(f, io.LimitReader(tr, maxDownloadSize))
			f.Close()
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported entry %q", header.Name)
		}
	}
}

// checkBinary runs the new binary with -version: it must start on this machine and report the release version.
func checkBinary(ctx context.Context, path, want string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "-version").Output()
	if err != nil {
		return fmt.Errorf("The new binary doesn't run: %w", err)
	}
	if got := strings.TrimSpace(string(out)); got != want {
		return fmt.Errorf("The new binary reports version %q instead of %q", got, want)
	}
	return nil
}

// Restart replaces the process with the newly installed binary, keeping its PID,
// arguments and environment, so that it also works under systemd.
func Restart() {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err == nil {
		log.Printf("Restarting %s", exe)
		err = syscall.Exec(exe, os.Args, os.Environ())
	}
	log.Printf("Failed to restart, restart the panel manually: %v", err)
}

// StartAutoUpdater checks for a new release every few hours and installs it when enabled() is true.
func StartAutoUpdater(publicDir string, enabled func() bool) {
	const firstCheck = 1 * time.Minute
	const interval = 6 * time.Hour
	if canUpdate() != nil {
		return
	}
	go func() {
		time.Sleep(firstCheck)
		for {
			if enabled() {
				status := GetStatus(context.Background(), true)
				if status.UpdateAvailable && status.CannotUpdate == "" {
					if err := Apply(context.Background(), publicDir); err != nil {
						log.Printf("Automatic update failed: %v", err)
					} else {
						Restart()
					}
				}
			}
			time.Sleep(interval)
		}
	}()
	log.Println("Started auto updater")
}

// compareVersions compares "v1.2.3" style versions. A pre-release ("v1.2.3-rc1") is older than its release.
func compareVersions(a, b string) int {
	parse := func(v string) ([3]int, string) {
		v = strings.TrimPrefix(v, "v")
		core, pre, _ := strings.Cut(v, "-")
		var n [3]int
		for i, part := range strings.SplitN(core, ".", 3) {
			fmt.Sscanf(part, "%d", &n[i])
		}
		return n, pre
	}
	an, apre := parse(a)
	bn, bpre := parse(b)
	for i := range an {
		if an[i] != bn[i] {
			if an[i] > bn[i] {
				return 1
			}
			return -1
		}
	}
	switch {
	case apre == bpre:
		return 0
	case apre == "":
		return 1
	case bpre == "":
		return -1
	case apre > bpre:
		return 1
	default:
		return -1
	}
}
