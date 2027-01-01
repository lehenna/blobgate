package ratelimit

import (
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	now := time.Unix(0, 0)
	l := New()
	l.now = func() time.Time { return now }
	for i := range 3 {
		if _, ok := l.Allow("a", 60, 3); !ok {
			t.Fatalf("request %d of the burst rejected", i)
		}
	}
	wait, ok := l.Allow("a", 60, 3)
	if ok || wait.Round(time.Millisecond) != time.Second {
		t.Fatalf("out of tokens: ok=%v wait=%v", ok, wait)
	}
	if _, ok := l.Allow("b", 60, 3); !ok {
		t.Fatal("another key must not be affected")
	}
	now = now.Add(time.Second)
	if _, ok := l.Allow("a", 60, 3); !ok {
		t.Fatal("the token was not refilled")
	}
}
