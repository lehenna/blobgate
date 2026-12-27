package store

import (
	"blobgate/internal/domain"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"blobgate/internal/access"
)

var ctx = context.Background()

func setup(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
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
	must(t, s.CreateToken(ctx, uid, "ok", "h1", 0))
	must(t, s.CreateToken(ctx, uid, "caducado", "h2", now-1))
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
	s := setup(t)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range 9 {
		must(t, s.Backup(ctx, day.AddDate(0, 0, i), 7))
	}
	files, _ := filepath.Glob(filepath.Join(s.dir, "backups", "*"))
	if len(files) != 7 || filepath.Base(files[0]) != "blobgate-2026-01-03.db" {
		t.Fatal(files)
	}
}
