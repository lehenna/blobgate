package store

import (
	"context"
	"database/sql"
	"errors"

	"blobgate/internal/access"
	"blobgate/internal/domain"
)

const permCols = "g.can_read,g.can_write,g.can_delete,g.can_manage"

func permDest(p *access.Perm) []any { return []any{&p.Read, &p.Write, &p.Delete, &p.Manage} }

// AppFor devuelve una app activa y los permisos del usuario sobre ella.
// Sin permisos responde domain.ErrNotFound, igual que si la app no existiera.
func (s *Store) AppFor(ctx context.Context, u domain.User, slug string) (domain.App, access.Perm, error) {
	a, err := s.App(ctx, slug)
	if err != nil {
		return domain.App{}, access.Perm{}, err
	}
	if !a.Active {
		return domain.App{}, access.Perm{}, domain.ErrNotFound
	}
	if u.Admin {
		return a, access.All, nil
	}
	var p access.Perm
	err = s.db.QueryRowContext(ctx, "SELECT "+permCols+" FROM grants g WHERE g.user_id=? AND g.app_id=?", u.ID, a.ID).Scan(permDest(&p)...)
	if err != nil {
		return domain.App{}, access.Perm{}, s.mapErr(err)
	}
	if !p.Any() {
		return domain.App{}, access.Perm{}, domain.ErrNotFound
	}
	return a, p, nil
}

// AppsFor lista las apps activas que el usuario puede ver.
func (s *Store) AppsFor(ctx context.Context, u domain.User) ([]domain.AppAccess, error) {
	if u.Admin {
		apps, err := s.Apps(ctx)
		var out []domain.AppAccess
		for _, a := range apps {
			if a.Active {
				out = append(out, domain.AppAccess{App: a, Perm: access.All})
			}
		}
		return out, err
	}
	return query(ctx, s, func(r *sql.Rows, x *domain.AppAccess) error {
		return r.Scan(append(appDest(&x.App), permDest(&x.Perm)...)...)
	}, "SELECT "+appCols+","+permCols+appFrom+"JOIN grants g ON g.app_id=a.id WHERE g.user_id=? AND a.active ORDER BY a.name,a.slug", u.ID)
}

// GrantMatrix lista todas las apps con los permisos asignados al usuario.
func (s *Store) GrantMatrix(ctx context.Context, userID int64) ([]domain.AppAccess, error) {
	return query(ctx, s, func(r *sql.Rows, x *domain.AppAccess) error {
		return r.Scan(append(appDest(&x.App), permDest(&x.Perm)...)...)
	}, "SELECT "+appCols+",coalesce(g.can_read,FALSE),coalesce(g.can_write,FALSE),coalesce(g.can_delete,FALSE),coalesce(g.can_manage,FALSE)"+
		appFrom+"LEFT JOIN grants g ON g.app_id=a.id AND g.user_id=? ORDER BY a.name,a.slug", userID)
}

// AppUsers lista los usuarios con algún permiso en la app.
func (s *Store) AppUsers(ctx context.Context, appID int64) ([]domain.UserAccess, error) {
	return query(ctx, s, func(r *sql.Rows, x *domain.UserAccess) error {
		return r.Scan(append(userDest(&x.User), permDest(&x.Perm)...)...)
	}, "SELECT "+userCols+","+permCols+" FROM grants g JOIN users u ON u.id=g.user_id WHERE g.app_id=? ORDER BY lower(u.username)", appID)
}

// SetGrant asigna permisos. Con keepManage se conserva el valor actual de
// "manage": quien solo gestiona una app no puede concederlo ni quitarlo.
func (s *Store) SetGrant(ctx context.Context, userID, appID int64, p access.Perm, keepManage bool) error {
	return s.tx(ctx, func(tx txn) error {
		if keepManage {
			p.Manage = false
			err := tx.QueryRow("SELECT can_manage FROM grants WHERE user_id=? AND app_id=?", userID, appID).Scan(&p.Manage)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if !p.Any() {
			_, err := tx.Exec("DELETE FROM grants WHERE user_id=? AND app_id=?", userID, appID)
			return err
		}
		_, err := tx.Exec(`INSERT INTO grants VALUES(?,?,?,?,?,?) ON CONFLICT(user_id,app_id) DO UPDATE SET
			can_read=excluded.can_read,can_write=excluded.can_write,can_delete=excluded.can_delete,can_manage=excluded.can_manage`,
			userID, appID, p.Read, p.Write, p.Delete, p.Manage)
		return err
	})
}
