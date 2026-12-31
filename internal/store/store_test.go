package store_test

import (
	"blobgate/internal/domain"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"blobgate/internal/access"
	"blobgate/internal/store"
	"blobgate/internal/store/storetest"
)

var ctx = context.Background()

func setup(t *testing.T) *store.Store {
	t.Helper()
	s := storetest.Open(t)
	must(t, s.CreateBucket(ctx, domain.Bucket{Name: "uno", Endpoint: "https://S3.test/", Region: "gra", Bucket: "b1", AccessKey: "k", Secret: []byte("x")}))
	must(t, s.CreateBucket(ctx, domain.Bucket{Name: "dos", Endpoint: "https://s3.test", Region: "gra", Bucket: "b2", AccessKey: "k", Secret: []byte("x")}))
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func want(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("error = %v, se esperaba %v", err, target)
	}
}

func TestBucketsAndApps(t *testing.T) {
	s := setup(t)
	// El mismo bucket registrado dos veces saltaría la regla de prefijos.
	want(t, s.CreateBucket(ctx, domain.Bucket{Name: "copia", Endpoint: "https://s3.TEST", Region: "gra", Bucket: "b1", AccessKey: "k", Secret: []byte("x")}), domain.ErrDuplicate)
	must(t, s.CreateApp(ctx, domain.App{Slug: "a", BucketID: 1, Prefix: "tienda/fotos"}))
	want(t, s.CreateApp(ctx, domain.App{Slug: "b", BucketID: 1, Prefix: "tienda"}), domain.ErrOverlap)
	want(t, s.CreateApp(ctx, domain.App{Slug: "b", BucketID: 1, Prefix: "/tienda/fotos/x/"}), domain.ErrOverlap)
	want(t, s.CreateApp(ctx, domain.App{Slug: "b", BucketID: 1, Prefix: ""}), access.ErrBadPrefix)
	want(t, s.CreateApp(ctx, domain.App{Slug: "a", BucketID: 1, Prefix: "otro"}), domain.ErrDuplicate)
	want(t, s.CreateApp(ctx, domain.App{Slug: "b", BucketID: 99, Prefix: "otro"}), domain.ErrNotFound)
	must(t, s.CreateApp(ctx, domain.App{Slug: "b", BucketID: 2, Prefix: "tienda"})) // otro bucket: permitido
	must(t, s.CreateApp(ctx, domain.App{Slug: "c", BucketID: 1, Prefix: "tienda2"}))
	want(t, s.DeleteBucket(ctx, 1), domain.ErrInUse)
}

func TestLastAdmin(t *testing.T) {
	s := setup(t)
	a, err := s.CreateUser(ctx, domain.User{Username: "admin", PasswordHash: "h", Admin: true})
	must(t, err)
	want(t, s.SetUserFlags(ctx, a, false, true), domain.ErrLastAdmin)
	want(t, s.SetUserFlags(ctx, a, true, false), domain.ErrLastAdmin)
	want(t, s.DeleteUser(ctx, a), domain.ErrLastAdmin)
	if u, err := s.User(ctx, a); err != nil || !u.Admin || !u.Active {
		t.Fatal("el cambio no se revirtió", u, err)
	}
	_, err = s.CreateUser(ctx, domain.User{Username: "ADMIN"})
	want(t, err, domain.ErrDuplicate)
}

func TestGrantsAndTokens(t *testing.T) {
	s := setup(t)
	_, err := s.CreateUser(ctx, domain.User{Username: "admin", PasswordHash: "h", Admin: true})
	must(t, err)
	must(t, s.CreateApp(ctx, domain.App{Slug: "a", BucketID: 1, Prefix: "a"}))
	uid, err := s.CreateUser(ctx, domain.User{Username: "svc"})
	must(t, err)
	u, _ := s.User(ctx, uid)
	app, _ := s.App(ctx, "a")
	_, _, err = s.AppFor(ctx, u, "a")
	want(t, err, domain.ErrNotFound)

	must(t, s.SetGrant(ctx, uid, app.ID, access.Perm{Read: true, Manage: true}, true)) // un gestor no concede "manage"
	if _, p, _ := s.AppFor(ctx, u, "a"); p != (access.Perm{Read: true}) {
		t.Fatal(p)
	}
	must(t, s.SetGrant(ctx, uid, app.ID, access.Perm{Manage: true}, false))
	must(t, s.SetGrant(ctx, uid, app.ID, access.Perm{Write: true}, true)) // ni lo quita
	if _, p, _ := s.AppFor(ctx, u, "a"); p != (access.Perm{Write: true, Manage: true}) {
		t.Fatal(p)
	}
	must(t, s.SetAppActive(ctx, "a", false))
	_, _, err = s.AppFor(ctx, u, "a")
	want(t, err, domain.ErrNotFound)

	now := time.Now().Unix()
	must(t, s.CreateToken(ctx, uid, "ok", "h1", "", 0))
	must(t, s.CreateToken(ctx, uid, "caducado", "h2", "", now-1))
	if got, err := s.UserByToken(ctx, "h1"); err != nil || got.ID != uid {
		t.Fatal(got, err)
	}
	_, err = s.UserByToken(ctx, "h2")
	want(t, err, domain.ErrNotFound)
	want(t, s.DeleteToken(ctx, uid+1, 1), domain.ErrNotFound) // token de otro usuario
	must(t, s.SetUserFlags(ctx, uid, false, false))
	_, err = s.UserByToken(ctx, "h1")
	want(t, err, domain.ErrNotFound)
}

func TestSessionsEndWithPasswordChange(t *testing.T) {
	s := setup(t)
	id, err := s.CreateUser(ctx, domain.User{Username: "ana", PasswordHash: "h"})
	must(t, err)
	must(t, s.CreateSession(ctx, id, "s", time.Now().Add(time.Hour)))
	_, err = s.UserBySession(ctx, "s")
	must(t, err)
	must(t, s.SetPassword(ctx, id, "h2"))
	_, err = s.UserBySession(ctx, "s")
	want(t, err, domain.ErrNotFound)
}

func TestBackupRestores(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(dir)
	must(t, err)
	defer s.Close()
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range 9 {
		must(t, s.Backup(ctx, day.AddDate(0, 0, i), 7))
	}
	files, _ := filepath.Glob(filepath.Join(dir, "backups", "*"))
	if len(files) != 7 || filepath.Base(files[0]) != "blobgate-2026-01-03.db" {
		t.Fatal(files)
	}
}

// copy comprueba que todo llega y que la numeración sigue donde iba.
func copyAll(t *testing.T, from, to *store.Store) {
	t.Helper()
	admin, err := from.CreateUser(ctx, domain.User{Username: "admin", PasswordHash: "h", Admin: true})
	must(t, err)
	must(t, from.CreateApp(ctx, domain.App{Slug: "a", BucketID: 1, Prefix: "a"}))
	app, err := from.App(ctx, "a")
	must(t, err)
	must(t, from.SetGrant(ctx, admin, app.ID, access.Perm{Read: true}, false))
	must(t, from.CreateToken(ctx, admin, "ci", "h1", "", 0))
	must(t, from.CreateCDN(ctx, domain.CDN{Slug: "web", Cache: domain.CacheTTL, MaxAge: 60, Mounts: []domain.Mount{{Path: "", App: "a"}}}))
	must(t, from.SetMeta(ctx, "key_check", []byte{0, 1, 2}))

	must(t, from.CopyTo(ctx, to))

	u, err := to.UserByName(ctx, "ADMIN")
	must(t, err)
	if !u.Admin || !u.Active || u.ID != admin {
		t.Fatal(u)
	}
	got, err := to.App(ctx, "a")
	must(t, err)
	if got != app {
		t.Fatal(got, app)
	}
	_, err = to.UserByToken(ctx, "h1")
	must(t, err)
	cdn, err := to.CDNBySlug(ctx, "web")
	must(t, err)
	if len(cdn.Mounts) != 1 {
		t.Fatal(cdn)
	}
	if v, err := to.Meta(ctx, "key_check"); err != nil || len(v) != 3 {
		t.Fatal(v, err)
	}
	next, err := to.CreateUser(ctx, domain.User{Username: "nueva"})
	must(t, err)
	if next <= admin {
		t.Fatal("la numeración no siguió", next)
	}
	want(t, from.CopyTo(ctx, to), store.ErrNotEmpty)
}

func TestCopyBetweenSQLite(t *testing.T) {
	to, err := store.Open(t.TempDir())
	must(t, err)
	defer to.Close()
	copyAll(t, setup(t), to)
}

func TestCopyToPostgres(t *testing.T) {
	to, err := store.OpenPostgres(storetest.Postgres(t))
	must(t, err)
	defer to.Close()
	copyAll(t, setup(t), to)
}

// Las reglas leen antes de escribir: dos a la vez no pueden pasar las dos.
func TestRulesHoldUnderConcurrency(t *testing.T) {
	s := setup(t)
	errs := make(chan error)
	for i := range 8 {
		go func() {
			errs <- s.CreateApp(ctx, domain.App{Slug: fmt.Sprintf("a%d", i), BucketID: 1, Prefix: "mismo"})
		}()
	}
	created := 0
	for range 8 {
		if err := <-errs; err == nil {
			created++
		} else {
			want(t, err, domain.ErrOverlap)
		}
	}
	if created != 1 {
		t.Fatal("apps con el mismo prefijo:", created)
	}
}
