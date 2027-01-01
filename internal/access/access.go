// Package access defines the permissions and turns paths of an app into S3 keys.
package access

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"blobgate/internal/fault"
)

// Perm are a user's permissions on an app.
type Perm struct {
	Read   bool `json:"read"`
	Write  bool `json:"write"`
	Delete bool `json:"delete"`
	Manage bool `json:"manage"`
}

// All is the complete set, the one an admin has.
var All = Perm{Read: true, Write: true, Delete: true, Manage: true}

func (p Perm) Any() bool { return p.Read || p.Write || p.Delete || p.Manage }

// The single permissions, to ask for one when authorizing.
func CanRead(p Perm) bool   { return p.Read }
func CanWrite(p Perm) bool  { return p.Write }
func CanDelete(p Perm) bool { return p.Delete }
func CanManage(p Perm) bool { return p.Manage }

var ErrBadPath = errors.New("invalid path")

const ErrBadPrefix = fault.Rule("invalid prefix: use segments of letters, numbers, '.', '_' or '-' separated by '/'")

// maxKey is S3's limit for a key, in bytes.
const maxKey = 1024

// Key joins the app's prefix with a file path. It is the only point where
// a user's path becomes an S3 key.
func Key(appPrefix, path string) (string, error) {
	if err := checkPrefix(appPrefix); err != nil {
		return "", err
	}
	if path == "" || !validSegments(path) || len(appPrefix)+len(path) > maxKey {
		return "", ErrBadPath
	}
	return appPrefix + path, nil
}

// Folder returns the S3 prefix of an app's folder; "" is the root.
func Folder(appPrefix, folder string) (string, error) {
	folder = strings.TrimSuffix(folder, "/")
	if folder == "" {
		return appPrefix, checkPrefix(appPrefix)
	}
	k, err := Key(appPrefix, folder)
	if err != nil {
		return "", err
	}
	return k + "/", nil
}

func validSegments(path string) bool {
	if !utf8.ValidString(path) || strings.ContainsRune(path, '\\') {
		return false
	}
	for _, r := range path {
		if unicode.IsControl(r) {
			return false
		}
	}
	for seg := range strings.SplitSeq(path, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

func checkPrefix(p string) error {
	if !strings.HasSuffix(p, "/") || len(p) < 2 {
		return ErrBadPrefix
	}
	return nil
}

var prefixRe = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)

// NormalizePrefix validates an app's prefix and leaves it ending in "/".
func NormalizePrefix(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), "/")
	if len(p) > 256 || !prefixRe.MatchString(p) || !validSegments(p) {
		return "", ErrBadPrefix
	}
	return p + "/", nil
}

// Overlap tells whether two normalized prefixes share space.
func Overlap(a, b string) bool {
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}
