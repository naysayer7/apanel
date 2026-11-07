package files

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	dir := t.TempDir()
	var pngData bytes.Buffer
	png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 4, 3)))
	os.WriteFile(filepath.Join(dir, "photo.PNG"), pngData.Bytes(), 0644)
	os.WriteFile(filepath.Join(dir, "fake.png"), []byte("<html><script>alert(1)</script></html>"), 0644)
	os.WriteFile(filepath.Join(dir, "evil.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), 0644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("text"), 0644)

	serve := func(name string, header http.Header) (*httptest.ResponseRecorder, error) {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		for k, v := range header {
			r.Header[k] = v
		}
		w := httptest.NewRecorder()
		return w, Preview(w, r, filepath.Join(dir, name))
	}

	w, err := serve("photo.PNG", nil)
	if err != nil || w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" || !bytes.Equal(w.Body.Bytes(), pngData.Bytes()) {
		t.Errorf("png: %v, %d, %q", err, w.Code, w.Header().Get("Content-Type"))
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
		t.Errorf("missing sandbox policy: %q", csp)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "inline") {
		t.Errorf("headers: %v", w.Header())
	}

	// Revalidation answers 304 instead of sending the image again
	w, _ = serve("photo.PNG", http.Header{"If-Modified-Since": {w.Header().Get("Last-Modified")}})
	if w.Code != http.StatusNotModified {
		t.Errorf("revalidation: %d", w.Code)
	}

	// SVG is served, but scripts in it can't run under the sandbox policy
	w, err = serve("evil.svg", nil)
	if err != nil || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("svg: %v, %v", err, w.Header())
	}

	for _, name := range []string{"fake.png", "notes.txt", "."} {
		if _, err := serve(name, nil); !errors.Is(err, ErrNotImage) || HTTPStatus(err) != http.StatusBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
}
