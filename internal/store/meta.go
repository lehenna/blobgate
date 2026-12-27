package store

import (
	"context"
	"database/sql"
	"errors"
)

// Meta lee un valor suelto; nil si no existe.
func (s *Store) Meta(ctx context.Context, key string) ([]byte, error) {
	var v []byte
	err := s.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key=?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return v, err
}

// SetMeta guarda un valor; con nil lo borra.
func (s *Store) SetMeta(ctx context.Context, key string, value []byte) error {
	if value == nil {
		_, err := s.db.ExecContext(ctx, "DELETE FROM meta WHERE key=?", key)
		return err
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value)
	return err
}
