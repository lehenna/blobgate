// Package storetest opens the database the tests run on.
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

// Open gives an empty database: SQLite or, with BLOBGATE_TEST_DATABASE_URL, its
// own schema in that PostgreSQL, so every test serves both.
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

// Postgres creates an empty schema and returns its address; without PostgreSQL it skips the test.
func Postgres(t *testing.T) string {
	t.Helper()
	base := os.Getenv("BLOBGATE_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("BLOBGATE_TEST_DATABASE_URL is not set")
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
