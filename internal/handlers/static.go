package handlers

import (
	"apanel/internal/webui"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
)

func RegisterStaticFiles(server *http.ServeMux) {
	root := webui.Embedded()
	if root == nil {
		log.Print("No frontend embedded")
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
