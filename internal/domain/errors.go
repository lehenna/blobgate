// Package domain gathers Blobgate's entities and their rules. It knows nothing of SQLite, S3 or HTTP.
package domain

import (
	"errors"
	"regexp"
	"strings"

	"blobgate/internal/fault"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("insufficient permission")
)

const (
	ErrDuplicate = fault.Rule("an entry with that data already exists")
	ErrInUse     = fault.Rule("it is in use by an app")
	ErrOverlap   = fault.Rule("the prefix matches or overlaps that of another app in the same bucket")
	ErrLastAdmin = fault.Rule("at least one active admin with a password must remain")
	ErrSlug      = fault.Rule("invalid identifier: lowercase letters, numbers and hyphens (63 at most)")
	ErrUsername  = fault.Rule("invalid username: letters, numbers, '.', '_', '@' or '-' (64 at most)")
	ErrRequired  = fault.Rule("required fields are missing")
	ErrEndpoint  = fault.Rule("invalid endpoint (example: https://s3.gra.io.cloud.ovh.net)")
)

var slugRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// named validates the identifier and uses it as the name when no other was given.
func named(slug, name *string) error {
	*slug, *name = strings.TrimSpace(*slug), strings.TrimSpace(*name)
	if !slugRe.MatchString(*slug) {
		return ErrSlug
	}
	if *name == "" {
		*name = *slug
	}
	return nil
}
