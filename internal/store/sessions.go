package store

import (
	"context"
	"time"

	"blobgate/internal/domain"
)

func (s *Store) CreateSession(ctx context.Context, userID int64, hash string, expires time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=?", time.Now().Unix()); err != nil {
		return err
	}
	return s.exec(ctx, "INSERT INTO sessions(hash,user_id,expires_at) VALUES(?,?,?)", hash, userID, expires.Unix())
}

// UserBySession valida una sesión; exige que el usuario siga activo y con contraseña.
func (s *Store) UserBySession(ctx context.Context, hash string) (domain.User, error) {
	return s.userWhere(ctx, "JOIN sessions s ON s.user_id=u.id WHERE s.hash=? AND s.expires_at>? AND u.active=1 AND u.password_hash<>''",
		hash, time.Now().Unix())
}

func (s *Store) DeleteSession(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE hash=?", hash)
	return err
}
