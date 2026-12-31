package panel

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"blobgate/internal/auth"
	"blobgate/internal/config"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
)

const sessionTTL = 12 * time.Hour

var errSignInNeeded = httpError{http.StatusForbidden, "Only a signed-in person can do this, not a token."}

var errAttempts = httpError{http.StatusTooManyRequests, "Too many attempts. Try again in 15 minutes."}

type sessionStore interface {
	CreateSession(ctx context.Context, userID int64, hash string, expires time.Time) error
	UserBySession(ctx context.Context, hash string) (domain.User, error)
	DeleteSession(ctx context.Context, hash string) error
	UserByName(ctx context.Context, name string) (domain.User, error)
	UserByManagementToken(ctx context.Context, hash string) (domain.User, domain.Token, error)
}

// proxyPolicy dice de qué proxies se acepta la IP del visitante.
type proxyPolicy interface{ TrustedProxies() []netip.Prefix }

type sessions struct {
	cfg     *config.Config
	proxies proxyPolicy
	store   sessionStore
	limit   *auth.Limiter
}

func (s *sessions) routes(r router) {
	r.public("POST /api/login", s.login)
	r.public("POST /api/logout", s.logout)
	r.user("GET /api/session", func(w http.ResponseWriter, _ *http.Request, u domain.User) {
		httpx.JSON(w, http.StatusOK, toUser(u))
	})
}

func (s *sessions) cookieName() string {
	if s.cfg.SecureCookies() {
		return "__Host-blobgate"
	}
	return "blobgate"
}

func (s *sessions) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteStrictMode})
}

func (s *sessions) current(r *http.Request) (domain.User, error) {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return domain.User{}, err
	}
	return s.store.UserBySession(r.Context(), auth.HashToken(c.Value))
}

// require deja pasar a quien tiene una sesión válida o un token de gestión.
func (s *sessions) require(next handler) http.HandlerFunc {
	signedIn := s.signedIn(next)
	return func(w http.ResponseWriter, r *http.Request) {
		if value, ok := bearer(r); ok {
			s.withToken(w, r, value, next)
			return
		}
		signedIn(w, r)
	}
}

func bearer(r *http.Request) (string, bool) {
	scheme, value, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	return strings.TrimSpace(value), strings.EqualFold(scheme, "Bearer")
}

type tokenKey struct{}

// viaToken indica que la petición la hace un programa, no una persona con sesión.
func viaToken(r *http.Request) bool { return r.Context().Value(tokenKey{}) != nil }

func (s *sessions) withToken(w http.ResponseWriter, r *http.Request, value string, next handler) {
	u, t, err := s.store.UserByManagementToken(r.Context(), auth.HashToken(value))
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, httpError{http.StatusUnauthorized, "The token is not valid or has expired."})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	reading := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !reading && t.Scope != domain.ScopeManage {
		fail(w, httpError{http.StatusForbidden, "This token can only read."})
		return
	}
	if !reading {
		slog.Info("management token request", "user", u.Username, "token", t.Name, "method", r.Method, "path", r.URL.Path)
	}
	next(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, true)), u)
}

// signedIn exige una sesión: lo usan las acciones que un token no puede hacer.
func (s *sessions) signedIn(next handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := bearer(r); ok {
			fail(w, errSignInNeeded)
			return
		}
		u, err := s.current(r)
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, http.ErrNoCookie) {
			fail(w, httpError{http.StatusUnauthorized, "Your session has expired. Sign in again."})
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r, u)
	}
}

func (s *sessions) start(w http.ResponseWriter, r *http.Request, userID int64) error {
	id := auth.RandomString()
	if err := s.store.CreateSession(r.Context(), userID, auth.HashToken(id), time.Now().Add(sessionTTL)); err != nil {
		return err
	}
	s.setCookie(w, id, int(sessionTTL.Seconds()))
	return nil
}

func (s *sessions) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if !decode(w, r, &in) {
		return
	}
	name := strings.ToLower(strings.TrimSpace(in.Username))
	ip := auth.ClientIP(r, s.proxies.TrustedProxies())
	both := ip + "|" + name
	if !s.limit.Take(ip, 50) || !s.limit.Take(both, 8) {
		slog.Warn("login blocked after too many attempts", "ip", ip, "user", name)
		fail(w, errAttempts)
		return
	}
	u, err := s.store.UserByName(r.Context(), name)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		fail(w, err)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, in.Password) || !u.Active {
		slog.Warn("login failed", "ip", ip, "user", name)
		fail(w, httpError{http.StatusUnauthorized, "Incorrect username or password."})
		return
	}
	s.limit.Refund(ip)
	s.limit.Reset(both)
	if err := s.start(w, r, u.ID); err != nil {
		fail(w, err)
		return
	}
	slog.Info("login", "ip", ip, "user", u.Username)
	httpx.JSON(w, http.StatusOK, toUser(u))
}

func (s *sessions) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.cookieName()); err == nil {
		if err := s.store.DeleteSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			fail(w, err)
			return
		}
	}
	s.setCookie(w, "", -1)
	done(w)
}
