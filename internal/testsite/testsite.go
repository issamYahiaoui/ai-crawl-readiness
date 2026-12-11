// Package testsite serves the fixture sites in testdata/sites for tests, the demo
// and the benchmark. "{{ORIGIN}}" in a file is replaced with the server's origin.
package testsite

import (
	"bytes"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Handler serves the site in dir, waiting delay before every response.
func Handler(dir string, delay time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delay > 0 {
			time.Sleep(delay)
		}
		name := path.Clean("/" + r.URL.Path)
		if name == "/" {
			name = "/index.html"
		}
		body, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		origin := "http://" + r.Host
		body = bytes.ReplaceAll(body, []byte("{{ORIGIN}}"), []byte(origin))
		ctype := mime.TypeByExtension(filepath.Ext(name))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ctype)
		_, _ = w.Write(body)
	})
}

// DenyAgent answers 403 to every request whose User-Agent contains token, ignoring
// case, and passes the others to next: a firewall rule that blocks one crawler.
func DenyAgent(next http.Handler, token string) http.Handler {
	token = strings.ToLower(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(strings.ToLower(r.UserAgent()), token) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("<!doctype html><title>Access denied</title><p>Access denied.</p>"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Dir returns the path of a fixture site, relative to the repository root found
// by walking up from the working directory.
func Dir(site string) string {
	dir, _ := os.Getwd()
	for {
		candidate := filepath.Join(dir, "testdata", "sites", site)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return filepath.Join("testdata", "sites", site)
		}
		dir = parent
	}
}
