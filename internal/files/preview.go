package files

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var ErrNotImage = errors.New("not an image")

// Image types shown in previews, by extension. Only these are ever served inline.
var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
	".svg":  "image/svg+xml",
}

// Preview sends an image to be shown in the browser, unlike Download, which sends attachments.
//
// The files are served from the panel's origin, so a script inside one (SVG can have them)
// would act as the logged-in user. The sandbox policy forbids every script and request of the
// response, also when the preview URL is opened directly, and nosniff keeps the browser from
// treating the file as anything but the image type sent.
func Preview(w http.ResponseWriter, r *http.Request, path string) error {
	path, err := Resolve(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w", path, ErrNotImage)
	}
	contentType, ok := imageTypes[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return fmt.Errorf("%s: %w", path, ErrNotImage)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	// The content must be an image too, not e.g. HTML renamed to .png. SVG is text and isn't
	// recognized by sniffing, the sandbox policy is what makes it safe.
	if contentType != "image/svg+xml" {
		head := make([]byte, 512)
		n, err := io.ReadFull(f, head)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
			return err
		}
		sniffed := http.DetectContentType(head[:n])
		// AVIF and ICO aren't recognized by the sniffer, which then says application/octet-stream
		if !strings.HasPrefix(sniffed, "image/") && sniffed != "application/octet-stream" {
			return fmt.Errorf("%s: %w (content is %s)", path, ErrNotImage, sniffed)
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
	}

	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": info.Name()}))
	// Revalidated with If-Modified-Since, so that thumbnails aren't downloaded again on every visit
	h.Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	return nil
}
