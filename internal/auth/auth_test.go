package auth

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("long-pássword")
	if err != nil || !CheckPassword(h, "long-pássword") || CheckPassword(h, "other-password") || CheckPassword("", "") {
		t.Fatal("passwords", err)
	}
	for _, bad := range []string{"short", strings.Repeat("x", 73)} {
		if _, err := HashPassword(bad); err == nil {
			t.Errorf("accepted a password of %d bytes", len(bad))
		}
	}
}

func TestCipher(t *testing.T) {
	a, _ := NewCipher("key-one")
	b, _ := NewCipher("key-two")
	x := a.Encrypt("secret")
	if s, err := a.Decrypt(x); err != nil || s != "secret" {
		t.Fatal(s, err)
	}
	if strings.Contains(string(x), "secret") {
		t.Error("the secret shows in clear text")
	}
	if _, err := b.Decrypt(x); err == nil {
		t.Error("another key decrypted the secret")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	if !l.Take("k", 2) || !l.Take("k", 2) || l.Take("k", 2) || !l.Take("another", 2) {
		t.Fatal("wrong limit")
	}
	now = now.Add(2 * time.Minute)
	if !l.Take("k", 2) {
		t.Fatal("the window does not expire")
	}
}

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	for _, c := range []struct{ remote, xff, want string }{
		{"203.0.113.9:1", "1.2.3.4", "203.0.113.9"},           // direct: header ignored
		{"10.0.0.2:1", "1.2.3.4, 203.0.113.9", "203.0.113.9"}, // the forged part stays on the left
		{"10.0.0.2:1", "6.6.6.6, 203.0.113.9, 10.0.0.3", "203.0.113.9"},
		{"10.0.0.2:1", "", "10.0.0.2"},
		{"10.0.0.2:1", "garbage", "10.0.0.2"},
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
