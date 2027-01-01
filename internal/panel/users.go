package panel

import (
	"context"
	"log/slog"
	"net/http"

	"blobgate/internal/access"
	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
)

type userStore interface {
	passwordStore
	grantStore
	Users(ctx context.Context) ([]domain.User, error)
	User(ctx context.Context, id int64) (domain.User, error)
	CreateUser(ctx context.Context, u domain.User) (int64, error)
	SetUserFlags(ctx context.Context, id int64, admin, active bool) error
	DeleteUser(ctx context.Context, id int64) error
	App(ctx context.Context, slug string) (domain.App, error)
	GrantMatrix(ctx context.Context, userID int64) ([]domain.AppAccess, error)
}

type users struct {
	store    userStore
	sessions *sessions
	tokens   *tokens
}

type userJSON struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
	Active   bool   `json:"active"`
	APIOnly  bool   `json:"apiOnly"`
}

func toUser(u domain.User) userJSON {
	return userJSON{u.ID, u.Username, u.Admin, u.Active, u.APIOnly()}
}

var errAdminPassword = invalid("An admin needs a password.")

func (h *users) routes(r router) {
	r.admin("GET /api/users", h.list)
	r.admin("POST /api/users", h.create)
	r.admin("GET /api/users/{id}", h.withTarget(h.get))
	r.admin("PATCH /api/users/{id}", h.withTarget(h.update))
	r.admin("DELETE /api/users/{id}", h.withTarget(h.delete))
	r.adminPerson("PUT /api/users/{id}/password", h.password)
	r.admin("PUT /api/users/{id}/grants/{app}", h.withTarget(h.grant))
	r.admin("POST /api/users/{id}/tokens", h.withTarget(func(w http.ResponseWriter, req *http.Request, by, u domain.User) {
		// A program only gives tokens to users without a password, the ones of apps.
		if viaToken(req) && !u.APIOnly() {
			fail(w, errSignInNeeded)
			return
		}
		h.tokens.create(w, req, by, u, false)
	}))
	r.admin("DELETE /api/users/{id}/tokens/{tid}", func(w http.ResponseWriter, req *http.Request, by domain.User) {
		h.tokens.delete(w, req, by, pathID(req, "id"))
	})
}

// withTarget loads the user of the URL.
func (h *users) withTarget(next func(w http.ResponseWriter, r *http.Request, by, u domain.User)) handler {
	return func(w http.ResponseWriter, r *http.Request, by domain.User) {
		u, err := h.store.User(r.Context(), pathID(r, "id"))
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r, by, u)
	}
}

func (h *users) list(w http.ResponseWriter, r *http.Request, _ domain.User) {
	list, err := h.store.Users(r.Context())
	respond(w, mapSlice(list, toUser), err)
}

func (h *users) create(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in struct {
		Username, Password string
		Admin              bool
	}
	if !decode(w, r, &in) {
		return
	}
	if viaToken(r) && (in.Admin || in.Password != "") {
		fail(w, errSignInNeeded)
		return
	}
	if in.Admin && in.Password == "" {
		fail(w, errAdminPassword)
		return
	}
	n := domain.User{Username: in.Username, Admin: in.Admin}
	var err error
	if in.Password != "" {
		n.PasswordHash, err = auth.HashPassword(in.Password)
	}
	if err != nil {
		fail(w, err)
		return
	}
	id, err := h.store.CreateUser(r.Context(), n)
	if err != nil {
		fail(w, err)
		return
	}
	slog.Info("user created", "by", by.Username, "user", n.Username, "admin", n.Admin)
	httpx.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *users) get(w http.ResponseWriter, r *http.Request, _, u domain.User) {
	matrix, err := h.store.GrantMatrix(r.Context(), u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	tokens, err := h.tokens.list(r.Context(), u.ID)
	grants := mapSlice(matrix, func(x domain.AppAccess) appJSON { return toApp(x.App, x.Perm) })
	respond(w, map[string]any{"user": toUser(u), "grants": grants, "tokens": tokens}, err)
}

func (h *users) update(w http.ResponseWriter, r *http.Request, by, u domain.User) {
	var in struct{ Admin, Active *bool }
	if !decode(w, r, &in) {
		return
	}
	if viaToken(r) && in.Admin != nil && *in.Admin {
		fail(w, errSignInNeeded)
		return
	}
	if in.Admin != nil {
		u.Admin = *in.Admin
	}
	if in.Active != nil {
		u.Active = *in.Active
	}
	if u.Admin && u.APIOnly() {
		fail(w, errAdminPassword)
		return
	}
	err := h.store.SetUserFlags(r.Context(), u.ID, u.Admin, u.Active)
	finish(w, http.StatusNoContent, err, "user changed", "by", by.Username, "user", u.Username, "admin", u.Admin, "active", u.Active)
}

func (h *users) delete(w http.ResponseWriter, r *http.Request, by, u domain.User) {
	if u.ID == by.ID {
		fail(w, invalid("You cannot delete your own user."))
		return
	}
	err := h.store.DeleteUser(r.Context(), u.ID)
	finish(w, http.StatusNoContent, err, "user deleted", "by", by.Username, "user", u.Username)
}

func (h *users) password(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in struct{ Password string }
	if !decode(w, r, &in) {
		return
	}
	setPassword(w, r, h.store, h.sessions, by, pathID(r, "id"), in.Password)
}

func (h *users) grant(w http.ResponseWriter, r *http.Request, by, u domain.User) {
	var perm access.Perm
	if !decode(w, r, &perm) {
		return
	}
	app, err := h.store.App(r.Context(), r.PathValue("app"))
	if err != nil {
		fail(w, err)
		return
	}
	saveGrant(w, r, h.store, by, u, app, perm, false)
}
