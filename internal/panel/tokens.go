package panel

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
)

type tokenStore interface {
	Tokens(ctx context.Context, userID int64) ([]domain.Token, error)
	CreateToken(ctx context.Context, userID int64, name, hash, scope string, expiresAt int64) error
	DeleteToken(ctx context.Context, userID, id int64) error
}

// tokens is shared by "My account" and the user's page.
type tokens struct{ store tokenStore }

type tokenJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
	LastUsed  int64  `json:"lastUsed"`
	Expired   bool   `json:"expired"`
}

func (t *tokens) list(ctx context.Context, userID int64) ([]tokenJSON, error) {
	list, err := t.store.Tokens(ctx, userID)
	return mapSlice(list, func(t domain.Token) tokenJSON {
		return tokenJSON{t.ID, t.Name, t.Scope, t.CreatedAt, t.ExpiresAt, t.LastUsed, t.Expired()}
	}), err
}

// create answers with the token value, which is never shown again. Only with
// management can it be a management one.
func (t *tokens) create(w http.ResponseWriter, r *http.Request, by, owner domain.User, management bool) {
	var in struct {
		Name  string
		Scope string
		Days  int
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Days < 0 || in.Days > 3650 {
		fail(w, invalid("Expiration must be between 0 and 3650 days."))
		return
	}
	prefix := auth.TokenPrefix
	switch in.Scope {
	case domain.ScopeFiles:
	case domain.ScopeRead, domain.ScopeManage:
		if !management {
			fail(w, errAdminOnly)
			return
		}
		prefix = auth.ManagementPrefix
	default:
		fail(w, invalid("Unknown kind of token."))
		return
	}
	var expires int64
	if in.Days > 0 {
		expires = time.Now().AddDate(0, 0, in.Days).Unix()
	}
	value := prefix + auth.RandomString()
	if err := t.store.CreateToken(r.Context(), owner.ID, in.Name, auth.HashToken(value), in.Scope, expires); err != nil {
		fail(w, err)
		return
	}
	slog.Info("token created", "by", by.Username, "user", owner.Username, "scope", in.Scope)
	httpx.JSON(w, http.StatusCreated, map[string]string{"token": value})
}

func (t *tokens) delete(w http.ResponseWriter, r *http.Request, by domain.User, ownerID int64) {
	err := t.store.DeleteToken(r.Context(), ownerID, pathID(r, "tid"))
	finish(w, http.StatusNoContent, err, "token revoked", "by", by.Username, "user_id", ownerID)
}
