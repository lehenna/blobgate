package store

import (
	"context"
	"database/sql"

	"blobgate/internal/domain"
)

const userCols = "u.id,u.username,u.password_hash,u.is_admin,u.active"

func userDest(u *domain.User) []any {
	return []any{&u.ID, &u.Username, &u.PasswordHash, &u.Admin, &u.Active}
}

func (s *Store) Users(ctx context.Context) ([]domain.User, error) {
	return query(ctx, s, func(r *sql.Rows, u *domain.User) error { return r.Scan(userDest(u)...) },
		"SELECT "+userCols+" FROM users u ORDER BY lower(u.username)")
}

func (s *Store) userWhere(ctx context.Context, where string, args ...any) (domain.User, error) {
	var u domain.User
	err := s.db.QueryRowContext(ctx, "SELECT "+userCols+" FROM users u "+where, args...).Scan(userDest(&u)...)
	return u, s.mapErr(err)
}

func (s *Store) User(ctx context.Context, id int64) (domain.User, error) {
	return s.userWhere(ctx, "WHERE u.id=?", id)
}

func (s *Store) UserByName(ctx context.Context, name string) (domain.User, error) {
	return s.userWhere(ctx, "WHERE lower(u.username)=lower(?)", clean(name))
}

func (s *Store) CreateUser(ctx context.Context, u domain.User) (int64, error) {
	if err := u.Normalize(); err != nil {
		return 0, err
	}
	var id int64
	err := s.db.QueryRowContext(ctx, "INSERT INTO users(username,password_hash,is_admin,active) VALUES(?,?,?,TRUE) RETURNING id",
		u.Username, u.PasswordHash, u.Admin).Scan(&id)
	if err != nil {
		return 0, s.mapErr(err)
	}
	return id, nil
}

// changeUser applies a change and reverts it if it would leave the system without an admin.
func (s *Store) changeUser(ctx context.Context, q string, args ...any) error {
	return s.tx(ctx, func(tx txn) error {
		if err := txExec(tx, q, args...); err != nil {
			return err
		}
		var admins int
		if err := tx.QueryRow("SELECT count(*) FROM users WHERE is_admin AND active AND password_hash<>''").Scan(&admins); err != nil {
			return err
		}
		if admins == 0 {
			return domain.ErrLastAdmin
		}
		return nil
	})
}

func (s *Store) SetUserFlags(ctx context.Context, id int64, admin, active bool) error {
	return s.changeUser(ctx, "UPDATE users SET is_admin=?,active=? WHERE id=?", admin, active, id)
}

func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	return s.changeUser(ctx, "DELETE FROM users WHERE id=?", id)
}

// SetPassword changes the password and closes all the user's sessions.
func (s *Store) SetPassword(ctx context.Context, id int64, hash string) error {
	return s.tx(ctx, func(tx txn) error {
		if err := txExec(tx, "UPDATE users SET password_hash=? WHERE id=?", hash, id); err != nil {
			return err
		}
		_, err := tx.Exec("DELETE FROM sessions WHERE user_id=?", id)
		return err
	})
}
