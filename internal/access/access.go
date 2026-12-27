// Package access define los permisos y traduce rutas de una app a claves S3.
package access

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"blobgate/internal/fault"
)

// Perm son los permisos de un usuario sobre una app.
type Perm struct {
	Read   bool `json:"read"`
	Write  bool `json:"write"`
	Delete bool `json:"delete"`
	Manage bool `json:"manage"`
}

// All es el conjunto completo, el que tiene un admin.
var All = Perm{Read: true, Write: true, Delete: true, Manage: true}

func (p Perm) Any() bool { return p.Read || p.Write || p.Delete || p.Manage }

// Los permisos sueltos, para pedir uno al autorizar.
func CanRead(p Perm) bool   { return p.Read }
func CanWrite(p Perm) bool  { return p.Write }
func CanDelete(p Perm) bool { return p.Delete }
func CanManage(p Perm) bool { return p.Manage }

var ErrBadPath = errors.New("invalid path")

const ErrBadPrefix = fault.Rule("invalid prefix: use segments of letters, numbers, '.', '_' or '-' separated by '/'")

// maxKey es el límite de S3 para una clave, en bytes.
const maxKey = 1024

// Key une el prefijo de la app con una ruta de archivo. Es el único punto por
// el que una ruta de usuario se convierte en clave S3.
func Key(appPrefix, path string) (string, error) {
	if err := checkPrefix(appPrefix); err != nil {
		return "", err
	}
	if path == "" || !validSegments(path) || len(appPrefix)+len(path) > maxKey {
		return "", ErrBadPath
	}
	return appPrefix + path, nil
}

// Folder devuelve el prefijo S3 de una carpeta de la app; "" es la raíz.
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

// NormalizePrefix valida el prefijo de una app y lo deja terminado en "/".
func NormalizePrefix(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), "/")
	if len(p) > 256 || !prefixRe.MatchString(p) || !validSegments(p) {
		return "", ErrBadPrefix
	}
	return p + "/", nil
}

// Overlap indica si dos prefijos normalizados comparten espacio.
func Overlap(a, b string) bool {
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}
