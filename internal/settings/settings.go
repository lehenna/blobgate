// Package settings guarda las opciones que se cambian desde el panel sin reiniciar.
package settings

import (
	"context"
	"encoding/json"
	"maps"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"

	"blobgate/internal/fault"
)

const maxUploads = 256

const (
	ErrUploads = fault.Rule("simultaneous uploads must be between 1 and 256")
	ErrProxies = fault.Rule("trusted proxies must be IPs or CIDR networks separated by commas")
)

// Values son las opciones en uso.
type Values struct {
	CDN            bool   `json:"cdn"` // si los CDN sirven archivos
	MaxUploads     int    `json:"maxUploads"`
	TrustedProxies string `json:"trustedProxies"` // IP o redes separadas por comas
}

func (v Values) validate() error {
	if v.MaxUploads < 1 || v.MaxUploads > maxUploads {
		return ErrUploads
	}
	if _, err := ParseProxies(v.TrustedProxies); err != nil {
		return ErrProxies
	}
	return nil
}

// ParseProxies convierte una lista de IP o redes separadas por comas.
func ParseProxies(list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for s := range strings.SplitSeq(list, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		p, err := parsePrefix(s)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func parsePrefix(s string) (netip.Prefix, error) {
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		return p.Masked(), err
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(a, a.BitLen()), nil
}

// overrides deja solo lo que difiere de la instalación, para que el resto la
// siga aunque cambie. Devuelve nil si no difiere nada.
func overrides(v, defaults Values) ([]byte, error) {
	changed, err := fields(v)
	if err != nil {
		return nil, err
	}
	base, err := fields(defaults)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(changed, func(k string, value any) bool { return base[k] == value })
	if len(changed) == 0 {
		return nil, nil
	}
	return json.Marshal(changed)
}

func fields(v Values) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	return out, json.Unmarshal(raw, &out)
}

// Store guarda un valor opaco por clave. Devuelve nil si no existe.
type Store interface {
	Meta(ctx context.Context, key string) ([]byte, error)
	SetMeta(ctx context.Context, key string, value []byte) error
}

const key = "settings"

type state struct {
	values  Values
	proxies []netip.Prefix
	custom  bool
}

// Service da las opciones en uso: las de la instalación (variables de entorno)
// con lo que se haya cambiado en el panel por encima.
type Service struct {
	store    Store
	defaults Values

	mu       sync.Mutex // un cambio cada vez
	current  atomic.Pointer[state]
	onChange []func(Values)
}

func New(ctx context.Context, st Store, defaults Values) (*Service, error) {
	s := &Service{store: st, defaults: defaults}
	raw, err := st.Meta(ctx, key)
	if err != nil {
		return nil, err
	}
	values, custom := defaults, raw != nil
	if custom {
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, err
		}
	}
	s.apply(values, custom)
	return s, nil
}

func (s *Service) apply(v Values, custom bool) {
	proxies, _ := ParseProxies(v.TrustedProxies) // ya validados
	s.current.Store(&state{v, proxies, custom})
	for _, fn := range s.onChange {
		fn(v)
	}
}

// OnChange llama a fn ahora y tras cada cambio. Se registra al arrancar.
func (s *Service) OnChange(fn func(Values)) {
	s.onChange = append(s.onChange, fn)
	fn(s.Values())
}

func (s *Service) Values() Values { return s.current.Load().values }

// Custom indica si se usan opciones guardadas en el panel.
func (s *Service) Custom() bool { return s.current.Load().custom }

func (s *Service) CDNEnabled() bool { return s.Values().CDN }

func (s *Service) TrustedProxies() []netip.Prefix { return s.current.Load().proxies }

func (s *Service) Save(ctx context.Context, v Values) error {
	if err := v.validate(); err != nil {
		return err
	}
	raw, err := overrides(v, s.defaults)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SetMeta(ctx, key, raw); err != nil {
		return err
	}
	s.apply(v, raw != nil)
	return nil
}

// Reset vuelve a las opciones de la instalación.
func (s *Service) Reset(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SetMeta(ctx, key, nil); err != nil {
		return err
	}
	s.apply(s.defaults, false)
	return nil
}
