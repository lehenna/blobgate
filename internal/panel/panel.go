// Package panel sirve la interfaz web y la API JSON que utiliza.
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

// Store es todo lo que el panel pide a la base de datos. Cada recurso declara
// su parte y solo depende de ella.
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

// Storage es lo que el panel pide al almacenamiento.
type Storage interface {
	fileStorage
	bucketStorage
}

// resource es una parte del panel que registra sus propias rutas.
type resource interface {
	routes(router)
}

// Deps es lo que el panel necesita de fuera.
type Deps struct {
	Config   *config.Config
	Store    Store
	Storage  Storage
	Cipher   *auth.Cipher
	Settings Settings
	Releases Releases
	Version  string
	UI       fs.FS // archivos compilados de la interfaz
}

// New crea el panel.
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

	// Rechaza peticiones que cambian datos y vienen de otro origen (CSRF).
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
