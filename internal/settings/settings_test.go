package settings

import (
	"context"
	"testing"

	"blobgate/internal/store/storetest"
)

func TestService(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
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
		t.Fatal("does not start from the installation", s.Values())
	}
	for _, bad := range []Values{{MaxUploads: 0}, {MaxUploads: 999}, {MaxUploads: 1, TrustedProxies: "nginx"}} {
		if s.Save(ctx, bad) == nil {
			t.Fatal("accepted", bad)
		}
	}
	next := Values{CDN: false, MaxUploads: 4}
	if err := s.Save(ctx, next); err != nil || seen != next || len(s.TrustedProxies()) != 0 {
		t.Fatal(err, seen)
	}
	if again := open(); again.Values() != next || !again.Custom() {
		t.Fatal("not saved", again.Values())
	}
	// What was not changed follows the installation.
	if err := s.Save(ctx, Values{CDN: false, MaxUploads: 16, TrustedProxies: "10.0.0.0/8"}); err != nil {
		t.Fatal(err)
	}
	defaults.TrustedProxies = "192.168.0.0/16"
	if v := open().Values(); v.CDN || v.TrustedProxies != "192.168.0.0/16" {
		t.Fatal("does not follow the installation", v)
	}
	if err := s.Reset(ctx); err != nil || open().Values() != defaults || open().Custom() {
		t.Fatal("did not go back to the installation", err)
	}
}
