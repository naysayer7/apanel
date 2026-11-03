package handlers

import (
	"apanel/internal/webui"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
)

// RegisterStaticFiles serves the frontend from publicDir if it has one, otherwise from the
// copy embedded in the binary. Installs keep using publicDir, which the updater replaces.
func RegisterStaticFiles(publicDir string, server *http.ServeMux) {
	var root fs.FS
	if _, err := os.Stat(path.Join(publicDir, "index.html")); err == nil {
		root = os.DirFS(publicDir)
		log.Printf("Serving the frontend from %s", publicDir)
	} else if root = webui.Embedded(); root != nil {
		log.Println("Serving the embedded frontend")
	} else {
		log.Printf("No frontend: %s has no index.html and none is embedded", publicDir)
		return
	}

	fileServer := http.FileServerFS(root)
	server.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if hasFile(root, r.URL.Path) {
			fileServer.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, root, "index.html")
	})
}

// hasFile сообщает, можно ли отдать urlPath как статику: это обычный файл
// либо каталог с index.html внутри.
func hasFile(root fs.FS, urlPath string) bool {
	name := strings.TrimPrefix(path.Clean(urlPath), "/")
	if name == "" {
		name = "."
	}

	st, err := fs.Stat(root, name)
	if err != nil {
		return false
	}
	if !st.IsDir() {
		return true
	}

	_, err = fs.Stat(root, path.Join(name, "index.html"))
	return err == nil
}
