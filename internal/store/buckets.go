package store

import (
	"context"
	"database/sql"

	"blobgate/internal/domain"
)

const bucketCols = "b.id,b.name,b.endpoint,b.region,b.bucket,b.path_style,b.access_key,b.secret,b.version"

func bucketDest(b *domain.Bucket) []any {
	return []any{&b.ID, &b.Name, &b.Endpoint, &b.Region, &b.Bucket, &b.PathStyle, &b.AccessKey, &b.Secret, &b.Version}
}

func (s *Store) Buckets(ctx context.Context) ([]domain.Bucket, error) {
	return query(ctx, s, func(r *sql.Rows, b *domain.Bucket) error { return r.Scan(append(bucketDest(b), &b.Apps)...) },
		"SELECT "+bucketCols+",(SELECT count(*) FROM apps WHERE bucket_id=b.id) FROM buckets b ORDER BY lower(b.name)")
}

func (s *Store) Bucket(ctx context.Context, id int64) (domain.Bucket, error) {
	var b domain.Bucket
	err := s.db.QueryRowContext(ctx, "SELECT "+bucketCols+" FROM buckets b WHERE b.id=?", id).Scan(bucketDest(&b)...)
	return b, s.mapErr(err)
}

func (s *Store) CreateBucket(ctx context.Context, b domain.Bucket) error {
	if err := b.Normalize(); err != nil {
		return err
	}
	return s.exec(ctx, "INSERT INTO buckets(name,endpoint,region,bucket,path_style,access_key,secret) VALUES(?,?,?,?,?,?,?)",
		b.Name, b.Endpoint, b.Region, b.Bucket, b.PathStyle, b.AccessKey, b.Secret)
}

func (s *Store) SetBucketCredentials(ctx context.Context, id int64, accessKey string, secret []byte) error {
	if clean(accessKey) == "" || len(secret) == 0 {
		return domain.ErrRequired
	}
	return s.exec(ctx, "UPDATE buckets SET access_key=?,secret=?,version=version+1 WHERE id=?", clean(accessKey), secret, id)
}

func (s *Store) DeleteBucket(ctx context.Context, id int64) error {
	return s.exec(ctx, "DELETE FROM buckets WHERE id=?", id)
}
