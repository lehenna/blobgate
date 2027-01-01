// Package panel serves the web interface and the JSON API it uses.
package panel

import (
	"io/fs"
	"net/http"
	"time"

	"blobgate/internal/auth"
	"blobgate/internal/config"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
)

// Store is everything the panel asks of the database. Each resource declares
// its part and depends only on it.
type Store interface {
	httpx.Pinger
	sessionStore
	appStore
	fileStore
	accessStore
	userStore
	tokenStore
	bucketStore
	cdnStore
}

// Storage is what the panel asks of storage.
type Storage interface {
	fileStorage
	bucketStorage
}

// resource is a part of the panel that registers its own routes.
type resource interface {
	routes(router)
}

// Deps is what the panel needs from outside.
type Deps struct {
	Config   *config.Config
	Store    Store
	Storage  Storage
	Cipher   *auth.Cipher
	Settings Settings
	Releases Releases
	Version  string
	UI       fs.FS // compiled files of the interface
}

// New creates the panel.
func New(d Deps) (http.Handler, error) {
	cfg, st, storage, c, ui := d.Config, d.Store, d.Storage, d.Cipher, d.UI
	limit := auth.NewLimiter(15 * time.Minute)
	sessions := &sessions{cfg: cfg, proxies: d.Settings, store: st, limit: limit}
	tokens := &tokens{store: st}

	m := http.NewServeMux()
	m.Handle("GET /healthz", httpx.Health(st))
	m.Handle("/", spa(ui))
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { fail(w, domain.ErrNotFound) })

	routes := router{m, sessions}
	for _, r := range []resource{
		sessions,
		&account{store: st, sessions: sessions, tokens: tokens, limit: limit},
		&apps{store: st},
		&files{store: st, storage: storage},
		&appAccess{store: st},
		&users{store: st, sessions: sessions, tokens: tokens},
		&buckets{store: st, storage: storage, cipher: c},
		&cdns{store: st, settings: d.Settings, listening: cfg.CDNAddr != ""},
		&system{settings: d.Settings, releases: d.Releases, version: d.Version},
	} {
		r.routes(routes)
	}

	// Rejects requests that change data and come from another origin (CSRF).
	csrf := http.NewCrossOriginProtection()
	if cfg.PublicURL != nil {
		if err := csrf.AddTrustedOrigin(cfg.PublicURL.Scheme + "://" + cfg.PublicURL.Host); err != nil {
			return nil, err
		}
	}
	return headers(csrf.Handler(m)), nil
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' blob:; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
