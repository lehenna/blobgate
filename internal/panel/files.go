package panel

import (
	"context"
	"mime"
	"net/http"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
	"blobgate/internal/objects"
)

type fileStore interface{ domain.AppFinder }

type fileStorage interface {
	httpx.Source
	httpx.Sink
	List(ctx context.Context, a domain.App, folder, cursor string, limit int32, recursive bool) (objects.Listing, error)
}

type files struct {
	store   fileStore
	storage fileStorage
}

type appHandler func(http.ResponseWriter, *http.Request, domain.User, domain.App)

// withApp loads the app of the URL and requires a permission on it.
func withApp(st domain.AppFinder, allowed func(access.Perm) bool, next appHandler) handler {
	return func(w http.ResponseWriter, r *http.Request, u domain.User) {
		app, err := domain.Authorize(r.Context(), st, u, r.PathValue("app"), allowed)
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r, u, app)
	}
}

func (h *files) routes(r router) {
	r.user("GET /api/apps/{app}/files", withApp(h.store, access.CanRead, h.list))
	r.user("GET /api/apps/{app}/object", withApp(h.store, access.CanRead, h.download))
	r.user("PUT /api/apps/{app}/object", withApp(h.store, access.CanWrite, h.upload))
	r.user("DELETE /api/apps/{app}/object", withApp(h.store, access.CanDelete, h.delete))
}

func (h *files) list(w http.ResponseWriter, r *http.Request, _ domain.User, app domain.App) {
	q := r.URL.Query()
	l, err := h.storage.List(r.Context(), app, q.Get("path"), q.Get("cursor"), 200, false)
	respond(w, l, err)
}

func (h *files) download(w http.ResponseWriter, r *http.Request, _ domain.User, app domain.App) {
	path := r.URL.Query().Get("path")
	// Always as an attachment: an uploaded HTML must not run in the panel.
	name := path[strings.LastIndex(path, "/")+1:]
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	if err := httpx.Send(w, r, h.storage, app, path, "private, no-cache"); err != nil {
		w.Header().Del("Content-Disposition")
		fail(w, err)
	}
}

func change(r *http.Request, u domain.User, app domain.App) httpx.Change {
	return httpx.Change{Via: "panel", User: u, App: app, Path: r.URL.Query().Get("path")}
}

func (h *files) upload(w http.ResponseWriter, r *http.Request, u domain.User, app domain.App) {
	if err := httpx.Save(w, r, h.storage, change(r, u, app)); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *files) delete(w http.ResponseWriter, r *http.Request, u domain.User, app domain.App) {
	if err := httpx.Remove(r.Context(), h.storage, change(r, u, app)); err != nil {
		fail(w, err)
		return
	}
	done(w)
}
