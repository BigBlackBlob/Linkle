package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestStaticAPICacheControlHeaders(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "assets"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "index.html"), []byte("<!doctype html>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "assets", "index-abc123.js"), []byte("console.log(1)"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "favicon.svg"), []byte("<svg/>"), 0o644))

	router := chi.NewRouter()
	NewStaticAPI(root).Routes(router)

	t.Run("hashed assets are immutable", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/index-abc123.js", nil))
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "public, max-age=31536000, immutable", rec.Header().Get("Cache-Control"))
	})

	t.Run("index and SPA fallback are no-cache", func(t *testing.T) {
		for _, target := range []string{"/", "/rooms/demo"} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
			require.Equal(t, http.StatusOK, rec.Code, target)
			require.Equal(t, "no-cache", rec.Header().Get("Cache-Control"), target)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/index.html", nil))
		require.Equal(t, http.StatusMovedPermanently, rec.Code)
		require.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	})

	t.Run("root static files use short public cache", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "public, max-age=3600", rec.Header().Get("Cache-Control"))
	})

	t.Run("reserved API paths return 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
