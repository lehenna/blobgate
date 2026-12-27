package domain

import (
	"regexp"
	"strconv"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/fault"
)

// CacheMode decide cómo guardan los archivos navegadores y proxies.
type CacheMode string

const (
	CacheRevalidate CacheMode = "revalidate" // pregunta siempre: los cambios se ven al momento
	CacheTTL        CacheMode = "ttl"        // durante MaxAge segundos
	CacheImmutable  CacheMode = "immutable"  // un año: cambiar exige otro nombre
)

const (
	defaultMaxAge = 3600
	maxMaxAge     = 365 * 24 * 3600
	maxRate       = 1_000_000
	maxMounts     = 50
)

const (
	ErrDomain    = fault.Rule("invalid domain (example: cdn.example.com)")
	ErrCache     = fault.Rule("invalid cache settings")
	ErrRate      = fault.Rule("invalid request limit")
	ErrOrigin    = fault.Rule("invalid CORS origin: use '*' or something like https://example.com")
	ErrMounts    = fault.Rule("add between 1 and 50 folders, each with a different public path")
	ErrMountPath = fault.Rule("invalid folder or public path")
	ErrMountApp  = fault.Rule("that app no longer exists")
)

var (
	domainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)
	originRe = regexp.MustCompile(`^https?://[A-Za-z0-9.-]+(:[0-9]{1,5})?$`)
)

// CDN publica sin token las carpetas montadas, y nada más.
type CDN struct {
	ID        int64     `json:"-"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"` // opcional
	Cache     CacheMode `json:"cache"`
	MaxAge    int       `json:"maxAge"`    // segundos, solo con CacheTTL
	RateLimit int       `json:"rateLimit"` // peticiones por minuto e IP; 0 = sin límite
	Burst     int       `json:"burst"`
	CORS      string    `json:"cors"` // origen permitido; "" = sin CORS
	Mounts    []Mount   `json:"mounts"`
}

// Mount publica la carpeta Folder de una app en la ruta Path del CDN.
type Mount struct {
	Path   string `json:"path"`   // "" es la raíz
	App    string `json:"app"`    // identificador de la app
	Folder string `json:"folder"` // "" es toda la app
	Target App    `json:"-"`      // la app, al leer de la base de datos
}

// Normalize limpia la configuración de un CDN y la valida.
func (c *CDN) Normalize() error {
	if err := named(&c.Slug, &c.Name); err != nil {
		return err
	}
	c.Domain = strings.ToLower(strings.Trim(strings.TrimSpace(c.Domain), "."))
	if c.Domain != "" && (len(c.Domain) > 253 || !domainRe.MatchString(c.Domain)) {
		return ErrDomain
	}
	if err := c.normalizeCache(); err != nil {
		return err
	}
	if err := c.normalizeRate(); err != nil {
		return err
	}
	c.CORS = strings.TrimSuffix(strings.TrimSpace(c.CORS), "/")
	if c.CORS != "" && c.CORS != "*" && !originRe.MatchString(c.CORS) {
		return ErrOrigin
	}
	return c.normalizeMounts()
}

func (c *CDN) normalizeCache() error {
	if c.Cache == "" {
		c.Cache = CacheTTL
	}
	if c.Cache != CacheRevalidate && c.Cache != CacheTTL && c.Cache != CacheImmutable {
		return ErrCache
	}
	if c.MaxAge == 0 {
		c.MaxAge = defaultMaxAge
	}
	if c.MaxAge < 0 || c.MaxAge > maxMaxAge {
		return ErrCache
	}
	return nil
}

func (c *CDN) normalizeRate() error {
	if c.RateLimit < 0 || c.RateLimit > maxRate || c.Burst < 0 || c.Burst > maxRate {
		return ErrRate
	}
	if c.Burst == 0 {
		c.Burst = c.RateLimit
	}
	return nil
}

func (c *CDN) normalizeMounts() error {
	if len(c.Mounts) == 0 || len(c.Mounts) > maxMounts {
		return ErrMounts
	}
	seen := map[string]bool{}
	for i := range c.Mounts {
		m := &c.Mounts[i]
		m.Path, m.Folder = strings.Trim(strings.TrimSpace(m.Path), "/"), strings.Trim(strings.TrimSpace(m.Folder), "/")
		for _, p := range []string{m.Path, m.Folder} {
			if _, err := access.Folder("x/", p); err != nil {
				return ErrMountPath
			}
		}
		if seen[m.Path] {
			return ErrMounts
		}
		seen[m.Path] = true
	}
	return nil
}

// Resolve elige el montaje más específico para una ruta pública y devuelve el
// resto de la ruta, relativo a su carpeta.
func (c CDN) Resolve(path string) (Mount, string, bool) {
	var best Mount
	rest, found := "", false
	for _, m := range c.Mounts {
		r, ok := path, m.Path == ""
		if !ok {
			r, ok = strings.CutPrefix(path, m.Path+"/")
		}
		if ok && r != "" && (!found || len(m.Path) > len(best.Path)) {
			best, rest, found = m, r, true
		}
	}
	return best, rest, found
}

// CacheControl es la cabecera de los archivos que sirve este CDN.
func (c CDN) CacheControl() string {
	switch c.Cache {
	case CacheRevalidate:
		return "public, no-cache"
	case CacheImmutable:
		return "public, max-age=" + strconv.Itoa(maxMaxAge) + ", immutable"
	}
	return "public, max-age=" + strconv.Itoa(c.MaxAge)
}
