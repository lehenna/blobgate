package panel

import (
	"context"
	"net/http"

	"blobgate/internal/domain"
	"blobgate/internal/httpx"
	"blobgate/internal/settings"
)

// Settings are the options that change while running.
type Settings interface {
	proxyPolicy
	Values() settings.Values
	Custom() bool
	Save(ctx context.Context, v settings.Values) error
	Reset(ctx context.Context) error
}

// Releases says which is the latest published version.
type Releases interface {
	Latest(ctx context.Context) (string, error)
}

type system struct {
	settings Settings
	releases Releases
	version  string
}

func (h *system) routes(r router) {
	r.admin("GET /api/system", h.get)
	r.admin("GET /api/system/latest", h.latest)
	r.admin("PUT /api/system/settings", h.save)
	r.admin("DELETE /api/system/settings", h.reset)
}

func (h *system) get(w http.ResponseWriter, _ *http.Request, _ domain.User) {
	httpx.JSON(w, http.StatusOK, map[string]any{"version": h.version, "settings": h.settings.Values(), "custom": h.settings.Custom()})
}

func (h *system) latest(w http.ResponseWriter, r *http.Request, _ domain.User) {
	latest, err := h.releases.Latest(r.Context())
	respond(w, map[string]string{"latest": latest}, err)
}

func (h *system) save(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in settings.Values
	if !decode(w, r, &in) {
		return
	}
	err := h.settings.Save(r.Context(), in)
	finish(w, http.StatusNoContent, err, "settings changed", "by", by.Username, "cdn", in.CDN, "max_uploads", in.MaxUploads, "trusted_proxies", in.TrustedProxies)
}

func (h *system) reset(w http.ResponseWriter, r *http.Request, by domain.User) {
	err := h.settings.Reset(r.Context())
	finish(w, http.StatusNoContent, err, "settings reset", "by", by.Username)
}
