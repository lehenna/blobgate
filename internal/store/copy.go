package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// table describe lo que se copia de una tabla al cambiar de motor.
type table struct {
	name, cols string
	bools      []string // SQLite las devuelve como 0 y 1
	ids        bool     // su "id" lo genera la base
}

// tables va en el orden que exigen las claves foráneas.
var tables = []table{
	{name: "meta", cols: "key,value"},
	{name: "buckets", cols: "id,name,endpoint,region,bucket,path_style,access_key,secret,version", bools: []string{"path_style"}, ids: true},
	{name: "users", cols: "id,username,password_hash,is_admin,active", bools: []string{"is_admin", "active"}, ids: true},
	{name: "apps", cols: "id,slug,name,bucket_id,prefix,active", bools: []string{"active"}, ids: true},
	{name: "grants", cols: "user_id,app_id,can_read,can_write,can_delete,can_manage", bools: []string{"can_read", "can_write", "can_delete", "can_manage"}},
	{name: "tokens", cols: "id,user_id,name,hash,scope,created_at,expires_at,last_used_at", ids: true},
	{name: "sessions", cols: "hash,user_id,expires_at"},
	{name: "cdns", cols: "id,slug,name,domain,cache,max_age,rate_limit,burst,cors", ids: true},
	{name: "cdn_mounts", cols: "cdn_id,path,app_id,folder"},
}

// ErrNotEmpty protege los datos del destino.
var ErrNotEmpty = errors.New("the destination database already has data")

// CopyTo copia todo a otra base vacía, de una sola vez: o entra entero o nada.
// El origen no se modifica.
func (s *Store) CopyTo(ctx context.Context, dst *Store) error {
	// El origen no toma el candado de escritura: si fuera la misma base que el
	// destino (otro esquema), se esperaría a sí mismo para siempre.
	tx, err := s.sql.BeginTx(ctx, s.dialect.snapshot())
	if err != nil {
		return err
	}
	defer tx.Rollback()
	from := txn{conn{tx, s.dialect.bind}, ctx}
	return dst.tx(ctx, func(to txn) error {
		for _, t := range tables {
			n, err := count(to, t.name)
			if err != nil {
				return err
			}
			if n > 0 {
				return ErrNotEmpty
			}
		}
		for _, t := range tables {
			if err := copyTable(from, to, t); err != nil {
				return fmt.Errorf("copy %s: %w", t.name, err)
			}
			if !t.ids {
				continue
			}
			if err := dst.dialect.resync(to, t.name); err != nil {
				return fmt.Errorf("copy %s: %w", t.name, err)
			}
		}
		return nil
	})
}

func count(tx txn, name string) (n int, err error) {
	return n, tx.QueryRow("SELECT count(*) FROM " + name).Scan(&n)
}

func copyTable(from, to txn, t table) error {
	cols := strings.Split(t.cols, ",")
	insert := "INSERT INTO " + t.name + "(" + t.cols + ") VALUES(?" + strings.Repeat(",?", len(cols)-1) + ")"
	rows, err := from.Query("SELECT " + t.cols + " FROM " + t.name)
	if err != nil {
		return err
	}
	defer rows.Close()
	values := make([]any, len(cols))
	dest := make([]any, len(cols))
	for i := range values {
		dest[i] = &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		for i, col := range cols {
			if n, ok := values[i].(int64); ok && slices.Contains(t.bools, col) {
				values[i] = n != 0
			}
		}
		if _, err := to.Exec(insert, values...); err != nil {
			return err
		}
	}
	return rows.Err()
}
