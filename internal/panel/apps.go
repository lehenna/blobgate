package panel

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/domain"
)

type appStore interface {
	Apps(ctx context.Context) ([]domain.App, error)
	AppsFor(ctx context.Context, u domain.User) ([]domain.AppAccess, error)
	CreateApp(ctx context.Context, a domain.App) error
	SetAppActive(ctx context.Context, slug string, active bool) error
	DeleteApp(ctx context.Context, slug string) error
}

type apps struct{ store appStore }

type appJSON struct {
	Slug   string      `json:"slug"`
	Name   string      `json:"name"`
	Active bool        `json:"active"`
	Bucket string      `json:"bucket,omitempty"` // solo para admin
	Prefix string      `json:"prefix,omitempty"`
	Perm   access.Perm `json:"perm"`
}

// toApp incluye dónde está la app: solo para respuestas a un admin.
func toApp(a domain.App, p access.Perm) appJSON {
	return appJSON{a.Slug, a.Name, a.Active, a.BucketName, a.Prefix, p}
}

func (h *apps) routes(r router) {
	r.user("GET /api/apps", h.list)
	r.admin("POST /api/apps", h.create)
	r.admin("PATCH /api/apps/{app}", h.update)
	r.admin("DELETE /api/apps/{app}", h.delete)
}

// list muestra lo que cada usuario puede ver; un admin ve también las inactivas.
func (h *apps) list(w http.ResponseWriter, r *http.Request, u domain.User) {
	if u.Admin {
		all, err := h.store.Apps(r.Context())
		respond(w, mapSlice(all, func(a domain.App) appJSON { return toApp(a, access.All) }), err)
		return
	}
	mine, err := h.store.AppsFor(r.Context(), u)
	respond(w, mapSlice(mine, func(x domain.AppAccess) appJSON {
		return appJSON{Slug: x.App.Slug, Name: x.App.Name, Active: true, Perm: x.Perm}
	}), err)
}

func (h *apps) create(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct {
		Slug, Name, Prefix string
		BucketID           int64
	}
	if !decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Prefix) == "" {
		in.Prefix = in.Slug
	}
	err := h.store.CreateApp(r.Context(), domain.App{Slug: in.Slug, Name: in.Name, BucketID: in.BucketID, Prefix: in.Prefix})
	if errors.Is(err, domain.ErrNotFound) {
		err = invalid("That bucket no longer exists.")
	}
	finish(w, http.StatusCreated, err, "app created", "by", u.Username, "app", in.Slug)
}

func (h *apps) update(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ Active *bool }
	if !decode(w, r, &in) {
		return
	}
	if in.Active == nil {
		fail(w, invalid("The active field is missing."))
		return
	}
	err := h.store.SetAppActive(r.Context(), r.PathValue("app"), *in.Active)
	finish(w, http.StatusNoContent, err, "app changed", "by", u.Username, "app", r.PathValue("app"), "active", *in.Active)
}

func (h *apps) delete(w http.ResponseWriter, r *http.Request, u domain.User) {
	err := h.store.DeleteApp(r.Context(), r.PathValue("app"))
	finish(w, http.StatusNoContent, err, "app deleted", "by", u.Username, "app", r.PathValue("app"))
}
