package domain

import (
	"regexp"
	"strings"
	"time"

	"blobgate/internal/access"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Admin        bool
	Active       bool
}

// APIOnly indica que el usuario no puede entrar al panel.
func (u User) APIOnly() bool { return u.PasswordHash == "" }

var userRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]{0,63}$`)

// Normalize limpia el nombre de un usuario nuevo y lo valida.
func (u *User) Normalize() error {
	u.Username = strings.TrimSpace(u.Username)
	if !userRe.MatchString(u.Username) {
		return ErrUsername
	}
	return nil
}

type UserAccess struct {
	User User
	Perm access.Perm
}

type Token struct {
	ID        int64
	Name      string
	CreatedAt int64
	ExpiresAt int64
	LastUsed  int64
}

func (t Token) Expired() bool { return t.ExpiresAt != 0 && t.ExpiresAt <= time.Now().Unix() }
