package access

import (
	"strings"
	"testing"
)

func TestKey(t *testing.T) {
	for _, p := range []string{"a.txt", "fotos/2026/á é.jpg", "a..b", "...", "%2e%2e/x", ".oculto"} {
		if k, err := Key("tienda/", p); err != nil || k != "tienda/"+p {
			t.Errorf("Key(%q) = %q, %v", p, k, err)
		}
	}
	for _, p := range []string{"", "/", "/a", "a/", "a//b", ".", "..", "../b", "a/../b", "a/./b", "a/..", `a\b`, `..\b`, "a\x00b", "a\nb", "\xff", strings.Repeat("a", 1024)} {
		if k, err := Key("tienda/", p); err == nil {
			t.Errorf("Key(%q) = %q, debía fallar", p, k)
		}
	}
	for _, prefix := range []string{"", "/", "tienda"} {
		if _, err := Key(prefix, "a"); err == nil {
			t.Errorf("prefijo %q aceptado", prefix)
		}
	}
}

func TestFolder(t *testing.T) {
	for in, want := range map[string]string{"": "t/", "/": "t/", "a": "t/a/", "a/b/": "t/a/b/"} {
		if got, err := Folder("t/", in); err != nil || got != want {
			t.Errorf("Folder(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"..", "../", "a/../..", "//", "a//"} {
		if got, err := Folder("t/", in); err == nil {
			t.Errorf("Folder(%q) = %q, debía fallar", in, got)
		}
	}
}

func TestPrefix(t *testing.T) {
	if p, err := NormalizePrefix(" /apps/tienda/ "); err != nil || p != "apps/tienda/" {
		t.Fatal(p, err)
	}
	for _, in := range []string{"", "/", "..", "a/../b", "a//b", "a b", "a\\b"} {
		if p, err := NormalizePrefix(in); err == nil {
			t.Errorf("NormalizePrefix(%q) = %q", in, p)
		}
	}
	if !Overlap("a/", "a/b/") || !Overlap("a/b/", "a/") || !Overlap("a/", "a/") || Overlap("tienda/", "tienda2/") {
		t.Error("Overlap incorrecto")
	}
}
