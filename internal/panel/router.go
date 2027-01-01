package panel

import (
	"net/http"

	"blobgate/internal/domain"
)

var errAdminOnly = httpError{http.StatusForbidden, "Only an admin can do this."}

type handler func(http.ResponseWriter, *http.Request, domain.User)

// router registers routes according to who can use them.
type router struct {
	mux      *http.ServeMux
	sessions *sessions
}

func (r router) public(pattern string, h http.HandlerFunc) { r.mux.HandleFunc(pattern, h) }

func (r router) user(pattern string, h handler) { r.mux.HandleFunc(pattern, r.sessions.require(h)) }

// person is for what requires being signed in: own passwords and tokens.
func (r router) person(pattern string, h handler) {
	r.mux.HandleFunc(pattern, r.sessions.signedIn(h))
}

func (r router) admin(pattern string, h handler) { r.user(pattern, adminOnly(h)) }

// adminPerson is an admin with a session.
func (r router) adminPerson(pattern string, h handler) { r.person(pattern, adminOnly(h)) }

func adminOnly(h handler) handler {
	return func(w http.ResponseWriter, req *http.Request, u domain.User) {
		if !u.Admin {
			fail(w, errAdminOnly)
			return
		}
		h(w, req, u)
	}
}
