// Package cdn serves the files of the published folders without a token.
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

// Finder looks up the configuration of a CDN.
type Finder interface {
	CDNByDomain(ctx context.Context, host string) (domain.CDN, error)
	CDNBySlug(ctx context.Context, slug string) (domain.CDN, error)
}

// Policy are the options that can change while running.
type Policy interface {
	CDNEnabled() bool
	TrustedProxies() []netip.Prefix // proxies whose client IP is accepted
}

type Handler struct {
	cdns   Finder
	files  httpx.Source
	policy Policy
	limit  *ratelimit.Limiter
	meta   *metaCache
}

// New creates the server of the CDNs.
func New(cdns Finder, files httpx.Source, policy Policy) *Handler {
	return &Handler{cdns, files, policy, ratelimit.New(), newMetaCache()}
}

// Forget drops what was known about a file that has changed.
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

// resolve picks the CDN by domain and, when none uses it, by the first
// segment of the path. It also returns the path inside the CDN.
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

// allow applies the CDN's request limit and answers 429 when exceeded.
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
	app.Prefix = prefix // the app, narrowed to the published folder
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
		// A range of an earlier version is useless: the whole file is sent.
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
