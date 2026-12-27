// Package api expone la API REST para las apps consumidoras.
package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
	"blobgate/internal/objects"
)

// Store es lo que la API necesita de la base de datos.
type Store interface {
	httpx.Pinger
	domain.AppFinder
	AppsFor(ctx context.Context, u domain.User) ([]domain.AppAccess, error)
	UserByToken(ctx context.Context, hash string) (domain.User, error)
}

// Files es lo que la API necesita del almacenamiento.
type Files interface {
	httpx.Source
	httpx.Sink
	List(ctx context.Context, a domain.App, folder, cursor string, limit int32, recursive bool) (objects.Listing, error)
}

type API struct {
	store Store
	files Files
}

func New(st Store, files Files) http.Handler {
	a := &API{st, files}
	m := http.NewServeMux()
	m.Handle("GET /healthz", httpx.Health(st))
	m.HandleFunc("GET /v1/me", a.user(a.me))
	m.HandleFunc("GET /v1/apps/{app}/objects", a.app(access.CanRead, a.list))
	m.HandleFunc("GET /v1/apps/{app}/objects/{path...}", a.app(access.CanRead, a.get)) // incluye HEAD
	m.HandleFunc("PUT /v1/apps/{app}/objects/{path...}", a.app(access.CanWrite, a.put))
	m.HandleFunc("DELETE /v1/apps/{app}/objects/{path...}", a.app(access.CanDelete, a.delete))
	return m
}

type userHandler func(http.ResponseWriter, *http.Request, domain.User)
type appHandler func(http.ResponseWriter, *http.Request, domain.User, domain.App)

func (a *API) user(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		token = strings.TrimSpace(token)
		if !strings.EqualFold(scheme, "Bearer") || !strings.HasPrefix(token, auth.TokenPrefix) {
			unauthorized(w)
			return
		}
		u, err := a.store.UserByToken(r.Context(), auth.HashToken(token))
		if errors.Is(err, domain.ErrNotFound) {
			unauthorized(w)
			return
		}
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		next(w, r, u)
	}
}

func (a *API) app(allowed func(access.Perm) bool, next appHandler) http.HandlerFunc {
	return a.user(func(w http.ResponseWriter, r *http.Request, u domain.User) {
		app, err := domain.Authorize(r.Context(), a.store, u, r.PathValue("app"), allowed)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		next(w, r, u, app)
	})
}

func (a *API) me(w http.ResponseWriter, r *http.Request, u domain.User) {
	apps, err := a.store.AppsFor(r.Context(), u)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	type item struct {
		App         string      `json:"app"`
		Name        string      `json:"name"`
		Permissions access.Perm `json:"permissions"`
	}
	list := make([]item, 0, len(apps))
	for _, x := range apps {
		list = append(list, item{x.App.Slug, x.App.Name, x.Perm})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"username": u.Username, "admin": u.Admin, "apps": list})
}

func (a *API) list(w http.ResponseWriter, r *http.Request, _ domain.User, app domain.App) {
	q := r.URL.Query()
	limit := 1000
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 1000 {
			httpx.Error(w, http.StatusBadRequest, "limit must be between 1 and 1000")
			return
		}
		limit = n
	}
	l, err := a.files.List(r.Context(), app, q.Get("prefix"), q.Get("cursor"), int32(limit), q.Get("recursive") == "true")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) get(w http.ResponseWriter, r *http.Request, _ domain.User, app domain.App) {
	if err := httpx.Send(w, r, a.files, app, r.PathValue("path"), "private, no-cache"); err != nil {
		httpx.Fail(w, err)
	}
}

func change(r *http.Request, u domain.User, app domain.App) httpx.Change {
	return httpx.Change{Via: "api", User: u, App: app, Path: r.PathValue("path")}
}

func (a *API) put(w http.ResponseWriter, r *http.Request, u domain.User, app domain.App) {
	c := change(r, u, app)
	if err := httpx.Save(w, r, a.files, c); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"path": c.Path})
}

func (a *API) delete(w http.ResponseWriter, r *http.Request, u domain.User, app domain.App) {
	if err := httpx.Remove(r.Context(), a.files, change(r, u, app)); err != nil {
		httpx.Fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="blobgate"`)
	httpx.Error(w, http.StatusUnauthorized, "invalid token")
}
