package domain

import (
	"context"

	"blobgate/internal/access"
)

type App struct {
	ID         int64
	Slug       string
	Name       string
	BucketID   int64
	BucketName string
	Prefix     string
	Active     bool
}

type AppAccess struct {
	App  App
	Perm access.Perm
}

// Normalize limpia los datos de una app nueva y los valida.
func (a *App) Normalize() error {
	if err := named(&a.Slug, &a.Name); err != nil {
		return err
	}
	prefix, err := access.NormalizePrefix(a.Prefix)
	a.Prefix = prefix
	return err
}

// AppFinder busca una app activa junto con los permisos de un usuario sobre ella.
type AppFinder interface {
	AppFor(ctx context.Context, u User, slug string) (App, access.Perm, error)
}

// Authorize devuelve la app solo si el usuario tiene el permiso pedido.
func Authorize(ctx context.Context, apps AppFinder, u User, slug string, allowed func(access.Perm) bool) (App, error) {
	app, perm, err := apps.AppFor(ctx, u, slug)
	if err != nil {
		return App{}, err
	}
	if !allowed(perm) {
		return App{}, ErrForbidden
	}
	return app, nil
}
