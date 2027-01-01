package panel

import (
	"context"
	"net/http"

	"blobgate/internal/domain"
	"blobgate/internal/settings"
)

type cdnStore interface {
	CDNs(ctx context.Context) ([]domain.CDN, error)
	CreateCDN(ctx context.Context, c domain.CDN) error
	UpdateCDN(ctx context.Context, slug string, c domain.CDN) error
	DeleteCDN(ctx context.Context, slug string) error
}

type cdns struct {
	store     cdnStore
	settings  interface{ Values() settings.Values }
	listening bool // whether the installation opened the CDN port
}

func (h *cdns) routes(r router) {
	r.admin("GET /api/cdns", h.list)
	r.admin("POST /api/cdns", h.create)
	r.admin("PUT /api/cdns/{cdn}", h.update)
	r.admin("DELETE /api/cdns/{cdn}", h.delete)
}

func (h *cdns) list(w http.ResponseWriter, r *http.Request, _ domain.User) {
	list, err := h.store.CDNs(r.Context())
	respond(w, map[string]any{"listening": h.listening, "enabled": h.settings.Values().CDN, "cdns": append([]domain.CDN{}, list...)}, err)
}

func (h *cdns) create(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in domain.CDN
	if !decode(w, r, &in) {
		return
	}
	err := h.store.CreateCDN(r.Context(), in)
	finish(w, http.StatusCreated, err, "cdn created", "by", by.Username, "cdn", in.Slug)
}

func (h *cdns) update(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in domain.CDN
	if !decode(w, r, &in) {
		return
	}
	slug := r.PathValue("cdn")
	err := h.store.UpdateCDN(r.Context(), slug, in)
	finish(w, http.StatusNoContent, err, "cdn changed", "by", by.Username, "cdn", slug)
}

func (h *cdns) delete(w http.ResponseWriter, r *http.Request, by domain.User) {
	slug := r.PathValue("cdn")
	err := h.store.DeleteCDN(r.Context(), slug)
	finish(w, http.StatusNoContent, err, "cdn deleted", "by", by.Username, "cdn", slug)
}
