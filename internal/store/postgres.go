package store

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"blobgate/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// OpenPostgres usa un PostgreSQL que se administra fuera de Blobgate: su
// disponibilidad, réplicas y copias son cosa de quien lo instala.
func OpenPostgres(url string) (*Store, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	// Tras un corte o un cambio de principal, las conexiones viejas no sirven.
	db.SetConnMaxLifetime(30 * time.Minute)
	return open(db, postgresDialect{}, "")
}

type postgresDialect struct{}

func (postgresDialect) bind(q string) string {
	var b strings.Builder
	n := 0
	for {
		before, after, found := strings.Cut(q, "?")
		b.WriteString(before)
		if !found {
			return b.String()
		}
		n++
		b.WriteString("$" + strconv.Itoa(n))
		q = after
	}
}

// lockKey identifica el candado de Blobgate dentro de la base ("blob").
const lockKey = 0x626c6f62

func (postgresDialect) lock(tx txn) error {
	_, err := tx.Exec("SELECT pg_advisory_xact_lock(?)", lockKey)
	return err
}

func (postgresDialect) version(tx txn) (int, error) {
	if _, err := tx.Exec("CREATE TABLE IF NOT EXISTS schema_version (version integer NOT NULL)"); err != nil {
		return 0, err
	}
	var v int
	err := tx.QueryRow("SELECT coalesce(max(version),0) FROM schema_version").Scan(&v)
	return v, err
}

func (postgresDialect) setVersion(tx txn, v int) error {
	_, err := tx.Exec("INSERT INTO schema_version(version) VALUES(?)", v)
	return err
}

func (postgresDialect) resync(tx txn, table string) error {
	_, err := tx.Exec("SELECT setval(pg_get_serial_sequence('" + table + "','id'), coalesce(max(id),1), max(id) IS NOT NULL) FROM " + table)
	return err
}

func (postgresDialect) snapshot() *sql.TxOptions {
	return &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}
}

func (postgresDialect) migrations() []string { return postgresMigrations }

func (postgresDialect) rule(err error) error {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return err
	}
	switch pe.Code {
	case "23505": // unique_violation
		return domain.ErrDuplicate
	case "23503", "23001": // foreign_key_violation, restrict_violation
		return domain.ErrInUse
	}
	return err
}
