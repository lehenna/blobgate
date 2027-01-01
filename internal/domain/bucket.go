package domain

import (
	"net/url"
	"strings"
)

type Bucket struct {
	ID        int64
	Name      string
	Endpoint  string
	Region    string
	Bucket    string
	PathStyle bool
	AccessKey string
	Secret    []byte // encrypted
	Version   int64  // changes when credentials are rotated
	Apps      int
}

// Normalize cleans up the data of a new bucket and validates it.
func (b *Bucket) Normalize() error {
	for _, f := range []*string{&b.Name, &b.Region, &b.Bucket, &b.AccessKey} {
		*f = strings.TrimSpace(*f)
		if *f == "" {
			return ErrRequired
		}
	}
	if len(b.Secret) == 0 {
		return ErrRequired
	}
	u, err := url.Parse(strings.TrimSpace(b.Endpoint))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || strings.Trim(u.Path, "/") != "" || u.User != nil || u.RawQuery != "" {
		return ErrEndpoint
	}
	b.Endpoint = u.Scheme + "://" + strings.ToLower(u.Host)
	return nil
}
