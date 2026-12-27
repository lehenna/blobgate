// Package cdn sirve sin token los archivos de las carpetas publicadas.
package cdn

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
	"blobgate/internal/objects"
	"blobgate/internal/ratelimit"
)

// Finder busca la configuración de un CDN.
type Finder interface {
	CDNByDomain(ctx context.Context, host string) (domain.CDN, error)
	CDNBySlug(ctx context.Context, slug string) (domain.CDN, error)
}

// Policy son las opciones que pueden cambiar en marcha.
type Policy interface {
	CDNEnabled() bool
	TrustedProxies() []netip.Prefix // proxies cuya IP de cliente se acepta
}

type Handler struct {
	cdns   Finder
	files  httpx.Source
	policy Policy
	limit  *ratelimit.Limiter
	meta   *metaCache
}

// New crea el servidor de los CDN.
func New(cdns Finder, files httpx.Source, policy Policy) *Handler {
	return &Handler{cdns, files, policy, ratelimit.New(), newMetaCache()}
}

// Forget olvida lo que se sabía de un archivo que ha cambiado.
func (h *Handler) Forget(bucketID int64, key string) { h.meta.forget(metaKey{bucketID, key}) }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
		w.Header().Set("Allow", "GET, HEAD, OPTIONS")
		httpx.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.policy.CDNEnabled() {
		httpx.Fail(w, domain.ErrNotFound)
		return
	}
	c, path, err := h.resolve(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	setCORS(w.Header(), c.CORS)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !h.allow(w, r, c) {
		return
	}
	if err := h.serve(w, r, c, path); err != nil {
		httpx.Fail(w, err)
	}
}

// resolve elige el CDN por el dominio y, si ninguno lo usa, por el primer
// tramo de la ruta. Devuelve también la ruta dentro del CDN.
func (h *Handler) resolve(r *http.Request) (domain.CDN, string, error) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	c, err := h.cdns.CDNByDomain(r.Context(), hostName(r.Host))
	if !errors.Is(err, domain.ErrNotFound) {
		return c, path, err
	}
	slug, rest, _ := strings.Cut(path, "/")
	c, err = h.cdns.CDNBySlug(r.Context(), slug)
	return c, rest, err
}

func hostName(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

func setCORS(h http.Header, origin string) {
	if origin == "" {
		return
	}
	h.Set("Access-Control-Allow-Origin", origin)
	h.Set("Access-Control-Allow-Methods", "GET, HEAD")
	h.Set("Access-Control-Allow-Headers", "Range")
	h.Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, ETag")
}

// allow aplica el límite de peticiones del CDN y responde 429 si se supera.
func (h *Handler) allow(w http.ResponseWriter, r *http.Request, c domain.CDN) bool {
	if c.RateLimit == 0 {
		return true
	}
	wait, ok := h.limit.Allow(c.Slug+"|"+auth.ClientIP(r, h.policy.TrustedProxies()), c.RateLimit, c.Burst)
	if ok {
		return true
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	httpx.Error(w, http.StatusTooManyRequests, "too many requests")
	return false
}

func (h *Handler) serve(w http.ResponseWriter, r *http.Request, c domain.CDN, path string) error {
	mount, name, ok := c.Resolve(path)
	if !ok || !mount.Target.Active {
		return domain.ErrNotFound
	}
	app := mount.Target
	prefix, err := access.Folder(app.Prefix, mount.Folder)
	if err != nil {
		return err
	}
	app.Prefix = prefix // la app, reducida a la carpeta publicada
	if isConditional(r) || r.Header.Get("If-Range") != "" {
		f, err := h.stat(r, app, name)
		if err != nil {
			return err
		}
		if notModified(r, f) {
			httpx.SetValidators(w.Header(), f, c.CacheControl())
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
		// Un rango de una versión anterior no sirve: se envía el archivo entero.
		if ifRange := r.Header.Get("If-Range"); ifRange != "" && ifRange != f.ETag {
			r.Header.Del("Range")
		}
	}
	return httpx.Send(w, r, h.files, app, name, c.CacheControl())
}

func (h *Handler) stat(r *http.Request, app domain.App, name string) (*objects.File, error) {
	key, err := access.Key(app.Prefix, name)
	if err != nil {
		return nil, err
	}
	return h.meta.get(metaKey{app.BucketID, key}, func() (*objects.File, error) {
		return h.files.Head(r.Context(), app, name)
	})
}
