// Package store guarda la configuración de Blobgate en SQLite o PostgreSQL.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"blobgate/internal/domain"
)

type Store struct {
	sql     *sql.DB
	db      conn
	dialect dialect
	dir     string // solo con SQLite: donde van sus copias
}

func open(db *sql.DB, d dialect, dir string) (*Store, error) {
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	s := &Store{sql: db, db: conn{db, d.bind}, dialect: d, dir: dir}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("database: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error                   { return s.sql.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.sql.PingContext(ctx) }

func (s *Store) migrate(ctx context.Context) error {
	migrations := s.dialect.migrations()
	return s.tx(ctx, func(tx txn) error {
		v, err := s.dialect.version(tx)
		if err != nil {
			return err
		}
		if v > len(migrations) {
			return fmt.Errorf("the database (version %d) is newer than this binary", v)
		}
		for ; v < len(migrations); v++ {
			if _, err := tx.Exec(migrations[v]); err != nil {
				return err
			}
			if err := s.dialect.setVersion(tx, v+1); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) tx(ctx context.Context, fn func(txn) error) error {
	tx, err := s.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	t := txn{conn{tx, s.dialect.bind}, ctx}
	if err := s.dialect.lock(t); err != nil {
		return err
	}
	if err := fn(t); err != nil {
		return s.mapErr(err)
	}
	return tx.Commit()
}

func (s *Store) mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return s.dialect.rule(err)
}

// exec ejecuta una escritura que debe afectar al menos a una fila.
func (s *Store) exec(ctx context.Context, q string, args ...any) error {
	res, err := s.db.ExecContext(ctx, q, args...)
	return s.mapErr(affected(res, err))
}

// txExec es exec dentro de una transacción.
func txExec(tx txn, q string, args ...any) error {
	res, err := tx.Exec(q, args...)
	return affected(res, err)
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func query[T any](ctx context.Context, s *Store, scan func(*sql.Rows, *T) error, q string, args ...any) ([]T, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// CheckKey confirma que la clave maestra es la misma con la que se creó la base.
func (s *Store) CheckKey(ctx context.Context, encrypt func(string) []byte, decrypt func([]byte) (string, error)) error {
	var v []byte
	err := s.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key='key_check'").Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return s.exec(ctx, "INSERT INTO meta(key,value) VALUES('key_check',?)", encrypt("blobgate"))
	}
	if err != nil {
		return err
	}
	_, err = decrypt(v)
	return err
}

func clean(s string) string { return strings.TrimSpace(s) }
