package settings

import (
	"context"
	"testing"

	"blobgate/internal/store"
)

func TestService(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	defaults := Values{CDN: true, MaxUploads: 16, TrustedProxies: "10.0.0.0/8"}
	open := func() *Service {
		s, err := New(ctx, st, defaults)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	var seen Values
	s.OnChange(func(v Values) { seen = v })
	if s.Values() != defaults || seen != defaults || s.Custom() || len(s.TrustedProxies()) != 1 {
		t.Fatal("no parte de la instalación", s.Values())
	}
	for _, bad := range []Values{{MaxUploads: 0}, {MaxUploads: 999}, {MaxUploads: 1, TrustedProxies: "nginx"}} {
		if s.Save(ctx, bad) == nil {
			t.Fatal("aceptado", bad)
		}
	}
	next := Values{CDN: false, MaxUploads: 4}
	if err := s.Save(ctx, next); err != nil || seen != next || len(s.TrustedProxies()) != 0 {
		t.Fatal(err, seen)
	}
	if again := open(); again.Values() != next || !again.Custom() {
		t.Fatal("no se guardó", again.Values())
	}
	// Lo que no se cambió sigue a la instalación.
	if err := s.Save(ctx, Values{CDN: false, MaxUploads: 16, TrustedProxies: "10.0.0.0/8"}); err != nil {
		t.Fatal(err)
	}
	defaults.TrustedProxies = "192.168.0.0/16"
	if v := open().Values(); v.CDN || v.TrustedProxies != "192.168.0.0/16" {
		t.Fatal("no sigue a la instalación", v)
	}
	if err := s.Reset(ctx); err != nil || open().Values() != defaults || open().Custom() {
		t.Fatal("no volvió a la instalación", err)
	}
}
