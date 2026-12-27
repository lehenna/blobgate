package store

import (
	"context"
	"database/sql"

	"blobgate/internal/access"
	"blobgate/internal/domain"
)

const appCols = "a.id,a.slug,a.name,a.bucket_id,b.name,a.prefix,a.active"
const appFrom = " FROM apps a JOIN buckets b ON b.id=a.bucket_id "

func appDest(a *domain.App) []any {
	return []any{&a.ID, &a.Slug, &a.Name, &a.BucketID, &a.BucketName, &a.Prefix, &a.Active}
}

func (s *Store) Apps(ctx context.Context) ([]domain.App, error) {
	return query(ctx, s, func(r *sql.Rows, a *domain.App) error { return r.Scan(appDest(a)...) },
		"SELECT "+appCols+appFrom+"ORDER BY a.name,a.slug")
}

func (s *Store) App(ctx context.Context, slug string) (domain.App, error) {
	var a domain.App
	err := s.db.QueryRowContext(ctx, "SELECT "+appCols+appFrom+"WHERE a.slug=?", slug).Scan(appDest(&a)...)
	return a, mapErr(err)
}

func (s *Store) CreateApp(ctx context.Context, a domain.App) error {
	if err := a.Normalize(); err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkOverlap(tx, a.BucketID, a.Prefix); err != nil {
			return err
		}
		var ok int
		if err := tx.QueryRow("SELECT 1 FROM buckets WHERE id=?", a.BucketID).Scan(&ok); err != nil {
			return err
		}
		_, err := tx.Exec("INSERT INTO apps(slug,name,bucket_id,prefix) VALUES(?,?,?,?)", a.Slug, a.Name, a.BucketID, a.Prefix)
		return err
	})
}

// checkOverlap impide que dos apps compartan espacio en un bucket.
func checkOverlap(tx *sql.Tx, bucketID int64, prefix string) error {
	rows, err := tx.Query("SELECT prefix FROM apps WHERE bucket_id=?", bucketID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var other string
		if err := rows.Scan(&other); err != nil {
			return err
		}
		if access.Overlap(prefix, other) {
			return domain.ErrOverlap
		}
	}
	return rows.Err()
}

func (s *Store) SetAppActive(ctx context.Context, slug string, active bool) error {
	return s.exec(ctx, "UPDATE apps SET active=? WHERE slug=?", active, slug)
}

// DeleteApp quita el registro y los permisos; los archivos siguen en el bucket.
func (s *Store) DeleteApp(ctx context.Context, slug string) error {
	return s.exec(ctx, "DELETE FROM apps WHERE slug=?", slug)
}
