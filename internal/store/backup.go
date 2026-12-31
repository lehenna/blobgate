package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Backup guarda una copia diaria coherente y conserva las `keep` más recientes.
// Solo con SQLite: las copias de PostgreSQL las hace quien lo administra.
func (s *Store) Backup(ctx context.Context, now time.Time, keep int) error {
	if s.dir == "" {
		return nil
	}
	dir := filepath.Join(s.dir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	dst := filepath.Join(dir, "blobgate-"+now.UTC().Format("2006-01-02")+".db")
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	tmp := dst + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", filepath.ToSlash(tmp)); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "blobgate-????-??-??.db"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for len(files) > keep {
		if err := os.Remove(files[0]); err != nil {
			return err
		}
		files = files[1:]
	}
	return nil
}
