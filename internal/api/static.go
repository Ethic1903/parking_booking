package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) registerStatic(mux *http.ServeMux) {
	webDir := filepath.Join("web")
	indexPath := filepath.Join(webDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return
	}

	fileServer := http.FileServer(http.Dir(webDir))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isReservedPath(r.URL.Path) {
			http.NotFound(w, r)
			return
		}

		relPath := strings.TrimPrefix(r.URL.Path, "/")
		if relPath == "" {
			http.ServeFile(w, r, indexPath)
			return
		}

		candidate := filepath.Join(webDir, filepath.FromSlash(relPath))
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		http.ServeFile(w, r, indexPath)
	}))
}

func isReservedPath(path string) bool {
	if path == "/healthz" || path == "/ws/updates" || path == "/api" {
		return true
	}
	return strings.HasPrefix(path, "/api/")
}
