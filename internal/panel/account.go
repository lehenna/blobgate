package panel

import (
	"net/http"

	"blobgate/internal/auth"
	"blobgate/internal/domain"
)

// account es lo que cada persona hace con su propio usuario.
type account struct {
	store    passwordStore
	sessions *sessions
	tokens   *tokens
	limit    *auth.Limiter
}

func (a *account) routes(r router) {
	r.person("PUT /api/account/password", a.password)
	r.person("GET /api/account/tokens", func(w http.ResponseWriter, req *http.Request, u domain.User) {
		list, err := a.tokens.list(req.Context(), u.ID)
		respond(w, list, err)
	})
	r.person("POST /api/account/tokens", func(w http.ResponseWriter, req *http.Request, u domain.User) {
		a.tokens.create(w, req, u, u, u.Admin)
	})
	r.person("DELETE /api/account/tokens/{tid}", func(w http.ResponseWriter, req *http.Request, u domain.User) {
		a.tokens.delete(w, req, u, u.ID)
	})
}

func (a *account) password(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ Current, Password string }
	if !decode(w, r, &in) {
		return
	}
	key := "password|" + u.Username
	if !a.limit.Take(key, 8) {
		fail(w, errAttempts)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, in.Current) {
		fail(w, invalid("The current password is not correct."))
		return
	}
	a.limit.Reset(key)
	setPassword(w, r, a.store, a.sessions, u, u.ID, in.Password)
}
