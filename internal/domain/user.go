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

// APIOnly tells that the user cannot sign in to the panel.
func (u User) APIOnly() bool { return u.PasswordHash == "" }

var userRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]{0,63}$`)

// Normalize cleans up the name of a new user and validates it.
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

// Scopes of a token. Management ones use the panel API; file ones, the apps API.
const (
	ScopeFiles  = ""
	ScopeRead   = "read"   // see everything, change nothing
	ScopeManage = "manage" // what its user can do, except creating access for people
)

type Token struct {
	ID        int64
	Name      string
	Scope     string
	CreatedAt int64
	ExpiresAt int64
	LastUsed  int64
}

func (t Token) Expired() bool { return t.ExpiresAt != 0 && t.ExpiresAt <= time.Now().Unix() }
