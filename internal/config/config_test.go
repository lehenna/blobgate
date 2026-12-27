package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(m map[string]string) (*Config, error) { return Load(func(k string) string { return m[k] }) }

func TestLoad(t *testing.T) {
	key := strings.Repeat("k", 32)
	f := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(f, []byte(key+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := load(map[string]string{"BLOBGATE_MASTER_KEY_FILE": f, "BLOBGATE_TRUSTED_PROXIES": "10.0.0.0/8, 192.168.1.5"})
	if err != nil || c.MasterKey != key || len(c.TrustedProxies) != 2 || c.ExposedWithoutTLS() || c.SecureCookies() {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = load(map[string]string{"BLOBGATE_MASTER_KEY": key, "BLOBGATE_PANEL_ADDR": "0.0.0.0:2562"})
	if err != nil || !c.ExposedWithoutTLS() {
		t.Fatal("falta el aviso de exposición", err)
	}
	c, err = load(map[string]string{"BLOBGATE_MASTER_KEY": key, "BLOBGATE_PANEL_ADDR": ":2562", "BLOBGATE_PUBLIC_URL": "https://x.test"})
	if err != nil || c.ExposedWithoutTLS() || !c.SecureCookies() {
		t.Fatal("https no reconocido", err)
	}
	for name, m := range map[string]map[string]string{
		"sin clave":     {},
		"clave corta":   {"BLOBGATE_MASTER_KEY": "corta"},
		"clave doble":   {"BLOBGATE_MASTER_KEY": key, "BLOBGATE_MASTER_KEY_FILE": f},
		"mismo puerto":  {"BLOBGATE_MASTER_KEY": key, "BLOBGATE_PANEL_ADDR": ":1", "BLOBGATE_API_ADDR": ":1"},
		"medio TLS":     {"BLOBGATE_MASTER_KEY": key, "BLOBGATE_TLS_CERT": "x"},
		"URL no válida": {"BLOBGATE_MASTER_KEY": key, "BLOBGATE_PUBLIC_URL": "blob.test"},
		"proxy malo":    {"BLOBGATE_MASTER_KEY": key, "BLOBGATE_TRUSTED_PROXIES": "nginx"},
	} {
		if _, err := load(m); err == nil {
			t.Errorf("%s: aceptado", name)
		}
	}
}

func TestCDNAddr(t *testing.T) {
	env := map[string]string{"BLOBGATE_MASTER_KEY": strings.Repeat("k", 32)}
	if c, err := load(env); err != nil || c.CDNAddr != "127.0.0.1:2564" {
		t.Fatal("el CDN debe estar activo por defecto", err)
	}
	env["BLOBGATE_CDN_ADDR"] = "off"
	if c, err := load(env); err != nil || c.CDNAddr != "" {
		t.Fatal("off debe cerrar el puerto", err)
	}
	env["BLOBGATE_CDN_ADDR"] = "127.0.0.1:2563"
	if _, err := load(env); err == nil {
		t.Fatal("puerto repetido aceptado")
	}
}
