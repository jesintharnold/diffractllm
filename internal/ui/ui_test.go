package ui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConsoleFiles(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	h, ok := handler(fstest.MapFS{
		"index.html": file("page"), "index.html.gz": file("page-gz"), ".gitkeep": file(""), "favicon.svg": file("icon"),
		"assets/app-1a2b.js": file("code"), "assets/app-1a2b.js.gz": file("code-gz"), "assets/sans.woff2": file("font"),
	})
	require.True(t, ok)

	const html, js, forever = "text/html; charset=utf-8", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable"
	for _, tc := range []struct {
		path, accept              string
		status                    int
		body, kind, cache, coding string
	}{
		{"/ui/", "", 200, "page", html, "no-cache", ""},
		{"/ui/", "gzip, br", 200, "page-gz", html, "no-cache", "gzip"},
		{"/ui/governance/budgets/b1", "", 200, "page", html, "no-cache", ""},
		{"/ui/models/gpt-5.js", "", 200, "page", html, "no-cache", ""}, // a client route that looks like a file
		{"/ui/assets", "", 200, "page", html, "no-cache", ""},
		{"/ui/.gitkeep", "", 200, "page", html, "no-cache", ""},
		{"/ui/favicon.svg", "gzip", 200, "icon", "image/svg+xml", "no-cache", ""}, // no .gz next to it
		{"/ui/assets/app-1a2b.js", "", 200, "code", js, forever, ""},
		{"/ui/assets/app-1a2b.js", "gzip", 200, "code-gz", js, forever, "gzip"},
		{"/ui/assets/sans.woff2", "gzip", 200, "font", "font/woff2", forever, ""},
		{"/ui/assets/old-9z.js", "", 404, "404 page not found\n", "text/plain; charset=utf-8", "", ""},
		{"/ui/assets/app-1a2b.js.gz", "", 404, "404 page not found\n", "text/plain; charset=utf-8", "", ""},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Accept-Encoding", tc.accept)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		head := rec.Header()
		got := []any{rec.Code, rec.Body.String(), head.Get("Content-Type"), head.Get("Cache-Control"), head.Get("Content-Encoding")}
		assert.Equal(t, []any{tc.status, tc.body, tc.kind, tc.cache, tc.coding}, got, tc.path)
		if tc.status == http.StatusOK {
			assert.Equal(t, csp, head.Get("Content-Security-Policy"), tc.path)
			assert.Equal(t, "nosniff", head.Get("X-Content-Type-Options"), tc.path)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/ui/", nil)
	req.URL.Path = "/ui/../ui.go"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNoConsoleWithoutABuild(t *testing.T) {
	_, ok := handler(fstest.MapFS{".gitkeep": {}})
	assert.False(t, ok)
}

// A new kind of file in the build needs a line in types, or the handler refuses it.
func TestEveryBuiltFileHasAType(t *testing.T) {
	require.NoError(t, fs.WalkDir(files, "dist", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != ".gitkeep" {
			assert.NotEmpty(t, types[path.Ext(strings.TrimSuffix(name, ".gz"))], name)
		}
		return err
	}))
}
