package store

import (
	"context"
	"database/sql"
	"errors"

	"blobgate/internal/domain"
)

const cdnCols = "c.id,c.slug,c.name,c.domain,c.cache,c.max_age,c.rate_limit,c.burst,c.cors"

func cdnDest(c *domain.CDN) []any {
	return []any{&c.ID, &c.Slug, &c.Name, &c.Domain, &c.Cache, &c.MaxAge, &c.RateLimit, &c.Burst, &c.CORS}
}

func (s *Store) CDNs(ctx context.Context) ([]domain.CDN, error) {
	list, err := query(ctx, s, func(r *sql.Rows, c *domain.CDN) error { return r.Scan(cdnDest(c)...) },
		"SELECT "+cdnCols+" FROM cdns c ORDER BY c.name,c.slug")
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Mounts, err = s.mounts(ctx, list[i].ID); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func (s *Store) CDNBySlug(ctx context.Context, slug string) (domain.CDN, error) {
	return s.cdnWhere(ctx, "c.slug=?", slug)
}

func (s *Store) CDNByDomain(ctx context.Context, host string) (domain.CDN, error) {
	if host == "" {
		return domain.CDN{}, domain.ErrNotFound
	}
	return s.cdnWhere(ctx, "c.domain=?", host)
}

func (s *Store) cdnWhere(ctx context.Context, where string, arg any) (domain.CDN, error) {
	var c domain.CDN
	err := s.db.QueryRowContext(ctx, "SELECT "+cdnCols+" FROM cdns c WHERE "+where, arg).Scan(cdnDest(&c)...)
	if err != nil {
		return c, mapErr(err)
	}
	c.Mounts, err = s.mounts(ctx, c.ID)
	return c, err
}

func (s *Store) mounts(ctx context.Context, cdnID int64) ([]domain.Mount, error) {
	return query(ctx, s, func(r *sql.Rows, m *domain.Mount) error {
		if err := r.Scan(append([]any{&m.Path, &m.Folder}, appDest(&m.Target)...)...); err != nil {
			return err
		}
		m.App = m.Target.Slug
		return nil
	}, "SELECT m.path,m.folder,"+appCols+appFrom+"JOIN cdn_mounts m ON m.app_id=a.id WHERE m.cdn_id=? ORDER BY m.path", cdnID)
}

func (s *Store) CreateCDN(ctx context.Context, c domain.CDN) error {
	if err := c.Normalize(); err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.Exec("INSERT INTO cdns(slug,name,domain,cache,max_age,rate_limit,burst,cors) VALUES(?,?,?,?,?,?,?,?)",
			c.Slug, c.Name, c.Domain, c.Cache, c.MaxAge, c.RateLimit, c.Burst, c.CORS)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		return insertMounts(tx, id, c.Mounts)
	})
}

// UpdateCDN sustituye toda la configuración. El identificador no cambia: forma parte de las URL.
func (s *Store) UpdateCDN(ctx context.Context, slug string, c domain.CDN) error {
	c.Slug = slug
	if err := c.Normalize(); err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRow("SELECT id FROM cdns WHERE slug=?", slug).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE cdns SET name=?,domain=?,cache=?,max_age=?,rate_limit=?,burst=?,cors=? WHERE id=?",
			c.Name, c.Domain, c.Cache, c.MaxAge, c.RateLimit, c.Burst, c.CORS, id); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM cdn_mounts WHERE cdn_id=?", id); err != nil {
			return err
		}
		return insertMounts(tx, id, c.Mounts)
	})
}

func insertMounts(tx *sql.Tx, cdnID int64, mounts []domain.Mount) error {
	for _, m := range mounts {
		var appID int64
		err := tx.QueryRow("SELECT id FROM apps WHERE slug=?", m.App).Scan(&appID)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrMountApp
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO cdn_mounts(cdn_id,path,app_id,folder) VALUES(?,?,?,?)", cdnID, m.Path, appID, m.Folder); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteCDN(ctx context.Context, slug string) error {
	return s.exec(ctx, "DELETE FROM cdns WHERE slug=?", slug)
}
