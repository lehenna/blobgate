package panel

import (
	"context"
	"log/slog"
	"net/http"

	"blobgate/internal/auth"
	"blobgate/internal/domain"
)

type passwordStore interface {
	SetPassword(ctx context.Context, id int64, hash string) error
}

// setPassword cambia la contraseña y cierra las sesiones de ese usuario, salvo
// la actual si es la suya.
func setPassword(w http.ResponseWriter, r *http.Request, st passwordStore, s *sessions, by domain.User, userID int64, pw string) {
	h, err := auth.HashPassword(pw)
	if err == nil {
		err = st.SetPassword(r.Context(), userID, h)
	}
	if err == nil && userID == by.ID {
		err = s.start(w, r, by.ID)
	}
	if err != nil {
		fail(w, err)
		return
	}
	slog.Info("password changed", "by", by.Username, "user_id", userID)
	done(w)
}
