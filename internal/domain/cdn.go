package domain

import (
	"regexp"
	"strconv"
	"strings"

	"blobgate/internal/access"
	"blobgate/internal/fault"
)

// CacheMode decides how browsers and proxies keep the files.
type CacheMode string

const (
	CacheRevalidate CacheMode = "revalidate" // always asks: changes show at once
	CacheTTL        CacheMode = "ttl"        // for MaxAge seconds
	CacheImmutable  CacheMode = "immutable"  // one year: changing requires another name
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

// CDN publishes the mounted folders without a token, and nothing else.
type CDN struct {
	ID        int64     `json:"-"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"` // optional
	Cache     CacheMode `json:"cache"`
	MaxAge    int       `json:"maxAge"`    // seconds, only with CacheTTL
	RateLimit int       `json:"rateLimit"` // requests per minute and IP; 0 = no limit
	Burst     int       `json:"burst"`
	CORS      string    `json:"cors"` // allowed origin; "" = no CORS
	Mounts    []Mount   `json:"mounts"`
}

// Mount publishes the Folder of an app at the Path of the CDN.
type Mount struct {
	Path   string `json:"path"`   // "" is the root
	App    string `json:"app"`    // app identifier
	Folder string `json:"folder"` // "" is the whole app
	Target App    `json:"-"`      // the app, when read from the database
}

// Normalize cleans up the configuration of a CDN and validates it.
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

// Resolve picks the most specific mount for a public path and returns the
// rest of the path, relative to its folder.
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

// CacheControl is the header of the files this CDN serves.
func (c CDN) CacheControl() string {
	switch c.Cache {
	case CacheRevalidate:
		return "public, no-cache"
	case CacheImmutable:
		return "public, max-age=" + strconv.Itoa(maxMaxAge) + ", immutable"
	}
	return "public, max-age=" + strconv.Itoa(c.MaxAge)
}
