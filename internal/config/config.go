// Package config lee la configuración desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"blobgate/internal/settings"
)

type Config struct {
	PanelAddr      string
	APIAddr        string
	CDNAddr        string   // "" = puerto cerrado
	PublicURL      *url.URL // nil si no se configuró
	TrustedProxies []netip.Prefix

	TrustedProxiesList string // como se escribió, para las opciones del panel
	TLSCert            string
	TLSKey             string
	DataDir            string
	DatabaseURL        string // "" = SQLite en DataDir
	MasterKey          string
	AdminPassword      string
	MaxUploads         int
}

// Load construye la configuración. getenv suele ser os.Getenv.
func Load(getenv func(string) string) (*Config, error) {
	def := func(name, fallback string) string {
		if v := strings.TrimSpace(getenv(name)); v != "" {
			return v
		}
		return fallback
	}
	c := &Config{
		PanelAddr: def("BLOBGATE_PANEL_ADDR", "127.0.0.1:2562"),
		APIAddr:   def("BLOBGATE_API_ADDR", "127.0.0.1:2563"),
		CDNAddr:   def("BLOBGATE_CDN_ADDR", "127.0.0.1:2564"),
		TLSCert:   def("BLOBGATE_TLS_CERT", ""),
		TLSKey:    def("BLOBGATE_TLS_KEY", ""),
	}
	db, err := LoadDatabase(getenv)
	if err != nil {
		return nil, err
	}
	c.DataDir, c.DatabaseURL = db.DataDir, db.URL
	if c.CDNAddr == "off" {
		c.CDNAddr = ""
	}
	if err := c.checkAddresses(); err != nil {
		return nil, err
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return nil, errors.New("BLOBGATE_TLS_CERT and BLOBGATE_TLS_KEY must be set together")
	}
	if raw := def("BLOBGATE_PUBLIC_URL", ""); raw != "" {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.Trim(u.Path, "/") != "" {
			return nil, fmt.Errorf("invalid BLOBGATE_PUBLIC_URL: %q (example: https://blobgate.example.com)", raw)
		}
		c.PublicURL = u
	}
	c.TrustedProxiesList = def("BLOBGATE_TRUSTED_PROXIES", "")
	if c.TrustedProxies, err = settings.ParseProxies(c.TrustedProxiesList); err != nil {
		return nil, errors.New("BLOBGATE_TRUSTED_PROXIES must be IPs or CIDR networks separated by commas")
	}
	n, err := strconv.Atoi(def("BLOBGATE_MAX_UPLOADS", "16"))
	if err != nil || n < 1 {
		return nil, errors.New("BLOBGATE_MAX_UPLOADS must be an integer greater than 0")
	}
	c.MaxUploads = n

	if c.MasterKey, err = secret(getenv, "BLOBGATE_MASTER_KEY"); err != nil {
		return nil, err
	}
	if len(c.MasterKey) < 32 {
		return nil, errors.New("BLOBGATE_MASTER_KEY is required and needs at least 32 random characters (for example: openssl rand -base64 32)")
	}
	if c.AdminPassword, err = secret(getenv, "BLOBGATE_ADMIN_PASSWORD"); err != nil {
		return nil, err
	}
	return c, nil
}

// listeners son las direcciones en las que escucha el servicio.
func (c *Config) listeners() []string {
	all := []string{c.PanelAddr, c.APIAddr}
	if c.CDNAddr != "" {
		all = append(all, c.CDNAddr)
	}
	return all
}

func (c *Config) checkAddresses() error {
	seen := map[string]bool{}
	for _, a := range c.listeners() {
		if _, _, err := net.SplitHostPort(a); err != nil {
			return fmt.Errorf("invalid listen address %q: %w", a, err)
		}
		if seen[a] {
			return errors.New("BLOBGATE_PANEL_ADDR, BLOBGATE_API_ADDR and BLOBGATE_CDN_ADDR must be different")
		}
		seen[a] = true
	}
	return nil
}

// secret lee NAME o, como alternativa, el archivo indicado en NAME_FILE.
func secret(getenv func(string) string, name string) (string, error) {
	v, file := getenv(name), getenv(name+"_FILE")
	if v != "" && file != "" {
		return "", fmt.Errorf("set %s or %s_FILE, not both", name, name)
	}
	if file == "" {
		return v, nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("%s_FILE: %w", name, err)
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// SecureCookies indica si el navegador llega al panel por HTTPS.
func (c *Config) SecureCookies() bool {
	return c.TLSCert != "" || (c.PublicURL != nil && c.PublicURL.Scheme == "https")
}

// ExposedWithoutTLS indica si algún puerto con credenciales escucha fuera de localhost sin HTTPS conocido.
func (c *Config) ExposedWithoutTLS() bool {
	// Los CDN no llevan credenciales: solo cuentan el panel y la API.
	return !c.SecureCookies() && (!isLoopback(c.PanelAddr) || !isLoopback(c.APIAddr))
}

func isLoopback(addr string) bool {
	host, _, _ := net.SplitHostPort(addr)
	if host == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

// Database dice dónde se guardan los datos. La usan también los comandos que no
// necesitan el resto de la configuración.
type Database struct {
	DataDir string
	URL     string // PostgreSQL; "" = SQLite en DataDir
}

func LoadDatabase(getenv func(string) string) (Database, error) {
	dir := strings.TrimSpace(getenv("BLOBGATE_DATA_DIR"))
	if dir == "" {
		dir = "./data"
	}
	u, err := secret(getenv, "BLOBGATE_DATABASE_URL")
	if err != nil {
		return Database{}, err
	}
	if u != "" && !IsPostgresURL(u) {
		return Database{}, errors.New("BLOBGATE_DATABASE_URL must start with postgres:// or postgresql://")
	}
	return Database{DataDir: dir, URL: u}, nil
}

func IsPostgresURL(u string) bool {
	return strings.HasPrefix(u, "postgres://") || strings.HasPrefix(u, "postgresql://")
}
