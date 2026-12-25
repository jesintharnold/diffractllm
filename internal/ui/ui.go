// Package ui serves the console that Vite builds into dist (npm run build in web).
package ui

import (
	"bytes"
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var files embed.FS

// Path is the one address of the console; base in web/vite.config.ts must match it.
const Path = "/ui/"

// Set by hand: on Windows the mime package reads the registry, which can return text/plain for .js.
var types = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8", ".svg": "image/svg+xml",
	".woff": "font/woff", ".woff2": "font/woff2",
}

// Vite writes this into index.html (html.cspNonce); each response replaces it with a new nonce.
const noncePlaceholder = "__CSP_NONCE__"

// No 'unsafe-inline' and no 'unsafe-eval': only tags that carry this response's nonce run.
func csp(nonce string) string {
	return "default-src 'none'; script-src 'nonce-" + nonce + "' 'strict-dynamic'; style-src 'self' 'nonce-" + nonce + "'; " +
		"img-src 'self' data:; font-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
}

// Handler serves the console. ok is false when the binary was built without it.
func Handler() (h http.Handler, ok bool) {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		return nil, false
	}
	return handler(dist)
}

func handler(dist fs.FS) (http.Handler, bool) {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, false
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, Path)
		asset := strings.HasPrefix(name, "assets/")
		if types[path.Ext(name)] == "" || !isFile(dist, name) {
			if asset {
				http.NotFound(w, r)
				return
			}
			name = "index.html" // a client route, such as /ui/governance/budgets
		}

		head := w.Header()
		head.Set("Content-Type", types[path.Ext(name)])
		head.Set("X-Content-Type-Options", "nosniff")
		head.Set("Cross-Origin-Resource-Policy", "same-origin")
		if name == "index.html" {
			nonce := rand.Text()
			head.Set("Content-Security-Policy", csp(nonce))
			head.Set("X-Frame-Options", "DENY")
			head.Set("Referrer-Policy", "no-referrer")
			head.Set("Cross-Origin-Opener-Policy", "same-origin")
			head.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			head.Set("Cache-Control", "no-store") // a stored page would reuse its nonce
			_, _ = w.Write(bytes.ReplaceAll(index, []byte(noncePlaceholder), []byte(nonce)))
			return
		}
		head.Set("Cache-Control", "no-cache")
		if asset { // the file name contains a hash of the content
			head.Set("Cache-Control", "public, max-age=31536000, immutable")
		}

		// The build writes a .gz next to each text file, so nothing is compressed per request.
		head.Add("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && isFile(dist, name+".gz") {
			head.Set("Content-Encoding", "gzip")
			name += ".gz"
		}
		http.ServeFileFS(w, r, dist, name)
	}), true
}

func isFile(dist fs.FS, name string) bool {
	info, err := fs.Stat(dist, name)
	return err == nil && !info.IsDir()
}
