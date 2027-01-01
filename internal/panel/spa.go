package panel

import (
	"io/fs"
	"net/http"
	"strings"
)

// spa serves the interface; paths without a file are resolved by the browser.
func spa(ui fs.FS) http.Handler {
	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			fail(w, httpError{http.StatusMethodNotAllowed, "Method not allowed."})
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		asset := strings.HasPrefix(name, "assets/")
		if info, err := fs.Stat(ui, name); err == nil && !info.IsDir() && name != "index.html" {
			cache := "no-cache"
			if asset { // Vite puts a hash in the name
				cache = "public, max-age=31536000, immutable"
			}
			w.Header().Set("Cache-Control", cache)
			files.ServeHTTP(w, r)
			return
		}
		if asset {
			http.NotFound(w, r)
			return
		}
		page, err := fs.ReadFile(ui, "index.html")
		if err != nil {
			http.Error(w, "The interface is not built. Run: pnpm --dir web build", http.StatusNotImplemented)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
}
