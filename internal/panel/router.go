package panel

import (
	"net/http"

	"blobgate/internal/domain"
)

type handler func(http.ResponseWriter, *http.Request, domain.User)

// router registra rutas según quién puede usarlas.
type router struct {
	mux      *http.ServeMux
	sessions *sessions
}

func (r router) public(pattern string, h http.HandlerFunc) { r.mux.HandleFunc(pattern, h) }

func (r router) user(pattern string, h handler) { r.mux.HandleFunc(pattern, r.sessions.require(h)) }

func (r router) admin(pattern string, h handler) {
	r.user(pattern, func(w http.ResponseWriter, req *http.Request, u domain.User) {
		if !u.Admin {
			fail(w, httpError{http.StatusForbidden, "Only an admin can do this."})
			return
		}
		h(w, req, u)
	})
}
