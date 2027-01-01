package panel

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"blobgate/internal/access"
	"blobgate/internal/domain"
)

type grantStore interface {
	SetGrant(ctx context.Context, userID, appID int64, p access.Perm, keepManage bool) error
}

type accessStore interface {
	domain.AppFinder
	grantStore
	AppUsers(ctx context.Context, appID int64) ([]domain.UserAccess, error)
	UserByName(ctx context.Context, name string) (domain.User, error)
}

// appAccess are the permissions of an app, for an admin or whoever has "manage".
type appAccess struct{ store accessStore }

type accessJSON struct {
	User userJSON    `json:"user"`
	Perm access.Perm `json:"perm"`
}

func (h *appAccess) routes(r router) {
	r.user("GET /api/apps/{app}/access", withApp(h.store, access.CanManage, h.list))
	r.user("PUT /api/apps/{app}/access/{username}", withApp(h.store, access.CanManage, h.save))
}

func (h *appAccess) list(w http.ResponseWriter, r *http.Request, _ domain.User, app domain.App) {
	list, err := h.store.AppUsers(r.Context(), app.ID)
	respond(w, mapSlice(list, func(x domain.UserAccess) accessJSON { return accessJSON{toUser(x.User), x.Perm} }), err)
}

func (h *appAccess) save(w http.ResponseWriter, r *http.Request, u domain.User, app domain.App) {
	var perm access.Perm
	if !decode(w, r, &perm) {
		return
	}
	target, err := h.store.UserByName(r.Context(), r.PathValue("username"))
	if errors.Is(err, domain.ErrNotFound) {
		err = invalid("That user does not exist.")
	}
	if err != nil {
		fail(w, err)
		return
	}
	saveGrant(w, r, h.store, u, target, app, perm, !u.Admin)
}

func saveGrant(w http.ResponseWriter, r *http.Request, st grantStore, by, to domain.User, app domain.App, p access.Perm, keepManage bool) {
	err := st.SetGrant(r.Context(), to.ID, app.ID, p, keepManage)
	finish(w, http.StatusNoContent, err, "permissions changed", "by", by.Username, "user", to.Username, "app", app.Slug, "permissions", fmt.Sprintf("%+v", p))
}
