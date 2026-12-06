package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
)

// StaticAPI serves the built Vue application and falls back to index.html for
// client-side routes. API and operational paths remain owned by earlier routes.
type StaticAPI struct{ root string }

func NewStaticAPI(root string) *StaticAPI {
	absolute, err := filepath.Abs(root)
	if err != nil {
		absolute = root
	}
	return &StaticAPI{root: absolute}
}

func (api *StaticAPI) Routes(r chi.Router) {
	r.Get("/", api.serve)
	r.Head("/", api.serve)
	r.Get("/*", api.serve)
	r.Head("/*", api.serve)
}

func (api *StaticAPI) serve(w http.ResponseWriter, r *http.Request) {
	if reservedStaticPath(r.URL.Path) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Not found")
		return
	}
	relative := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(r.URL.Path)), "/")
	path := filepath.Join(api.root, filepath.FromSlash(relative))
	isFallback := false
	if relative == "" {
		path = filepath.Join(api.root, "index.html")
		isFallback = true
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		path = filepath.Join(api.root, "index.html")
		isFallback = true
	}
	if _, err := os.Stat(path); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Not found")
		return
	}
	setStaticCacheHeaders(w.Header(), relative, isFallback)
	http.ServeFile(w, r, path)
}

func setStaticCacheHeaders(header http.Header, relative string, isFallback bool) {
	if isFallback || relative == "index.html" {
		header.Set("Cache-Control", "no-cache")
		return
	}
	if strings.HasPrefix(relative, "assets/") {
		header.Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	header.Set("Cache-Control", "public, max-age=3600")
}

func reservedStaticPath(path string) bool {
	for _, prefix := range []string{"/api/", "/actuator/", "/ws", "/media/", "/proxy/"} {
		if path == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
