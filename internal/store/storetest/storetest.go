// Package storetest abre la base de datos sobre la que corren las pruebas.
package storetest

import (
	"database/sql"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"blobgate/internal/store"
)

// Open da una base vacía: SQLite o, con BLOBGATE_TEST_DATABASE_URL, un esquema
// propio en ese PostgreSQL, así todas las pruebas sirven para los dos.
func Open(t *testing.T) *store.Store {
	t.Helper()
	s, err := open(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func open(t *testing.T) (*store.Store, error) {
	if os.Getenv("BLOBGATE_TEST_DATABASE_URL") == "" {
		return store.Open(t.TempDir())
	}
	return store.OpenPostgres(Postgres(t))
}

// Postgres crea un esquema vacío y devuelve su dirección; sin PostgreSQL salta la prueba.
func Postgres(t *testing.T) string {
	t.Helper()
	base := os.Getenv("BLOBGATE_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("BLOBGATE_TEST_DATABASE_URL no está definida")
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	if _, err := db.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DROP SCHEMA " + schema + " CASCADE")
		db.Close()
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}
