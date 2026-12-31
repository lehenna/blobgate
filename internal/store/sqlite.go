package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"blobgate/internal/domain"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Open abre la base SQLite del directorio de datos, la opción por defecto.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	dsn := filepath.ToSlash(filepath.Join(dir, "blobgate.db")) +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	return open(db, sqliteDialect{}, dir)
}

type sqliteDialect struct{}

func (sqliteDialect) bind(q string) string { return q }

// _txlock=immediate ya pone en fila a quienes escriben.
func (sqliteDialect) lock(txn) error { return nil }

func (sqliteDialect) version(tx txn) (int, error) {
	var v int
	err := tx.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

func (sqliteDialect) setVersion(tx txn, v int) error {
	_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v))
	return err
}

// SQLite sigue sola desde el mayor id.
func (sqliteDialect) resync(txn, string) error { return nil }

// Con _txlock=immediate, nadie escribe mientras se lee.
func (sqliteDialect) snapshot() *sql.TxOptions { return nil }

func (sqliteDialect) migrations() []string { return sqliteMigrations }

func (sqliteDialect) rule(err error) error {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return err
	}
	switch se.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return domain.ErrDuplicate
	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY, sqlite3.SQLITE_CONSTRAINT_TRIGGER:
		return domain.ErrInUse
	}
	return err
}
