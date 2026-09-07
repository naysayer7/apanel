package handlers

import (
	"log"
	"net/http"
	"path"
	"path/filepath"
)

func RegisterStaticFiles(publicDir string, server *http.ServeMux) {
	root := http.Dir(publicDir)
	fs := http.FileServer(root)
	index := filepath.Join(publicDir, "index.html")

	server.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if hasFile(root, r.URL.Path) {
			fs.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, index)
	})
	log.Printf("Static file server registered at / (root: %s)\n", publicDir)
}

// hasFile сообщает, можно ли отдать urlPath как статику: это обычный файл
// либо каталог с index.html внутри.
func hasFile(root http.Dir, urlPath string) bool {
	name := path.Clean(urlPath)

	f, err := root.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return false
	}
	if !st.IsDir() {
		return true
	}

	idx, err := root.Open(path.Join(name, "index.html"))
	if err != nil {
		return false
	}
	idx.Close()
	return true
}
