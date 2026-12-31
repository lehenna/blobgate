package store

import (
	"context"
	"database/sql"
	"time"

	"blobgate/internal/domain"
)

func (s *Store) Tokens(ctx context.Context, userID int64) ([]domain.Token, error) {
	return query(ctx, s, func(r *sql.Rows, t *domain.Token) error {
		return r.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.ExpiresAt, &t.LastUsed)
	}, "SELECT id,name,created_at,expires_at,last_used_at FROM tokens WHERE user_id=? ORDER BY id DESC", userID)
}

func (s *Store) CreateToken(ctx context.Context, userID int64, name, hash string, expiresAt int64) error {
	if clean(name) == "" {
		return domain.ErrRequired
	}
	return s.exec(ctx, "INSERT INTO tokens(user_id,name,hash,created_at,expires_at) VALUES(?,?,?,?,?)",
		userID, clean(name), hash, time.Now().Unix(), expiresAt)
}

func (s *Store) DeleteToken(ctx context.Context, userID, id int64) error {
	return s.exec(ctx, "DELETE FROM tokens WHERE id=? AND user_id=?", id, userID)
}

// UserByToken valida un token vigente de un usuario activo.
func (s *Store) UserByToken(ctx context.Context, hash string) (domain.User, error) {
	now := time.Now().Unix()
	var u domain.User
	var id, last int64
	err := s.db.QueryRowContext(ctx, "SELECT "+userCols+",t.id,t.last_used_at FROM tokens t JOIN users u ON u.id=t.user_id "+
		"WHERE t.hash=? AND u.active AND (t.expires_at=0 OR t.expires_at>?)", hash, now).Scan(append(userDest(&u), &id, &last)...)
	if err != nil {
		return domain.User{}, s.mapErr(err)
	}
	if now-last >= 60 { // evita una escritura por petición
		_, _ = s.db.ExecContext(ctx, "UPDATE tokens SET last_used_at=? WHERE id=?", now, id)
	}
	return u, nil
}
