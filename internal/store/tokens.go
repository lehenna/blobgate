package store

import (
	"context"
	"database/sql"
	"time"

	"blobgate/internal/domain"
)

func (s *Store) Tokens(ctx context.Context, userID int64) ([]domain.Token, error) {
	return query(ctx, s, func(r *sql.Rows, t *domain.Token) error {
		return r.Scan(&t.ID, &t.Name, &t.Scope, &t.CreatedAt, &t.ExpiresAt, &t.LastUsed)
	}, "SELECT id,name,scope,created_at,expires_at,last_used_at FROM tokens WHERE user_id=? ORDER BY id DESC", userID)
}

func (s *Store) CreateToken(ctx context.Context, userID int64, name, hash, scope string, expiresAt int64) error {
	if clean(name) == "" {
		return domain.ErrRequired
	}
	return s.exec(ctx, "INSERT INTO tokens(user_id,name,hash,scope,created_at,expires_at) VALUES(?,?,?,?,?,?)",
		userID, clean(name), hash, scope, time.Now().Unix(), expiresAt)
}

func (s *Store) DeleteToken(ctx context.Context, userID, id int64) error {
	return s.exec(ctx, "DELETE FROM tokens WHERE id=? AND user_id=?", id, userID)
}

// UserByToken valida un token de archivos vigente de un usuario activo.
func (s *Store) UserByToken(ctx context.Context, hash string) (domain.User, error) {
	u, _, err := s.useToken(ctx, hash, "t.scope=''")
	return u, err
}

// UserByManagementToken es UserByToken para la API de gestión.
func (s *Store) UserByManagementToken(ctx context.Context, hash string) (domain.User, domain.Token, error) {
	return s.useToken(ctx, hash, "t.scope<>''")
}

func (s *Store) useToken(ctx context.Context, hash, kind string) (domain.User, domain.Token, error) {
	now := time.Now().Unix()
	var u domain.User
	var t domain.Token
	err := s.db.QueryRowContext(ctx, "SELECT "+userCols+",t.id,t.name,t.scope,t.last_used_at FROM tokens t JOIN users u ON u.id=t.user_id "+
		"WHERE t.hash=? AND "+kind+" AND u.active AND (t.expires_at=0 OR t.expires_at>?)", hash, now).
		Scan(append(userDest(&u), &t.ID, &t.Name, &t.Scope, &t.LastUsed)...)
	if err != nil {
		return domain.User{}, domain.Token{}, s.mapErr(err)
	}
	if now-t.LastUsed >= 60 { // evita una escritura por petición
		_, _ = s.db.ExecContext(ctx, "UPDATE tokens SET last_used_at=? WHERE id=?", now, t.ID)
	}
	return u, t, nil
}
