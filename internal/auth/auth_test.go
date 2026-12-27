package auth

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("contraseña-larga")
	if err != nil || !CheckPassword(h, "contraseña-larga") || CheckPassword(h, "otra-contraseña") || CheckPassword("", "") {
		t.Fatal("contraseñas", err)
	}
	for _, bad := range []string{"corta", strings.Repeat("x", 73)} {
		if _, err := HashPassword(bad); err == nil {
			t.Errorf("aceptada contraseña de %d bytes", len(bad))
		}
	}
}

func TestCipher(t *testing.T) {
	a, _ := NewCipher("clave-uno")
	b, _ := NewCipher("clave-dos")
	x := a.Encrypt("secreto")
	if s, err := a.Decrypt(x); err != nil || s != "secreto" {
		t.Fatal(s, err)
	}
	if strings.Contains(string(x), "secreto") {
		t.Error("el secreto aparece en claro")
	}
	if _, err := b.Decrypt(x); err == nil {
		t.Error("otra clave descifró el secreto")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	if !l.Take("k", 2) || !l.Take("k", 2) || l.Take("k", 2) || !l.Take("otra", 2) {
		t.Fatal("límite incorrecto")
	}
	now = now.Add(2 * time.Minute)
	if !l.Take("k", 2) {
		t.Fatal("la ventana no caduca")
	}
}

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	for _, c := range []struct{ remote, xff, want string }{
		{"203.0.113.9:1", "1.2.3.4", "203.0.113.9"},           // directo: cabecera ignorada
		{"10.0.0.2:1", "1.2.3.4, 203.0.113.9", "203.0.113.9"}, // la parte falsificada queda a la izquierda
		{"10.0.0.2:1", "6.6.6.6, 203.0.113.9, 10.0.0.3", "203.0.113.9"},
		{"10.0.0.2:1", "", "10.0.0.2"},
		{"10.0.0.2:1", "basura", "10.0.0.2"},
		{"[2001:db8::5]:1", "", "2001:db8::/64"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := ClientIP(r, trusted); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}
