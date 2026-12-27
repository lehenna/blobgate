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
	CreateToken(ctx context.Context, userID int64, name, hash string, expiresAt int64) error
	DeleteToken(ctx context.Context, userID, id int64) error
}

// tokens lo comparten "Mi cuenta" y la ficha de usuario.
type tokens struct{ store tokenStore }

type tokenJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
	LastUsed  int64  `json:"lastUsed"`
	Expired   bool   `json:"expired"`
}

func (t *tokens) list(ctx context.Context, userID int64) ([]tokenJSON, error) {
	list, err := t.store.Tokens(ctx, userID)
	return mapSlice(list, func(t domain.Token) tokenJSON {
		return tokenJSON{t.ID, t.Name, t.CreatedAt, t.ExpiresAt, t.LastUsed, t.Expired()}
	}), err
}

// create responde con el valor del token, que no se vuelve a mostrar.
func (t *tokens) create(w http.ResponseWriter, r *http.Request, by, owner domain.User) {
	var in struct {
		Name string
		Days int
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Days < 0 || in.Days > 3650 {
		fail(w, invalid("Expiration must be between 0 and 3650 days."))
		return
	}
	var expires int64
	if in.Days > 0 {
		expires = time.Now().AddDate(0, 0, in.Days).Unix()
	}
	value := auth.TokenPrefix + auth.RandomString()
	if err := t.store.CreateToken(r.Context(), owner.ID, in.Name, auth.HashToken(value), expires); err != nil {
		fail(w, err)
		return
	}
	slog.Info("token created", "by", by.Username, "user", owner.Username)
	httpx.JSON(w, http.StatusCreated, map[string]string{"token": value})
}

func (t *tokens) delete(w http.ResponseWriter, r *http.Request, by domain.User, ownerID int64) {
	err := t.store.DeleteToken(r.Context(), ownerID, pathID(r, "tid"))
	finish(w, http.StatusNoContent, err, "token revoked", "by", by.Username, "user_id", ownerID)
}
