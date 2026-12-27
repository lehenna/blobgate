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
			t.Fatalf("petición %d de la ráfaga rechazada", i)
		}
	}
	wait, ok := l.Allow("a", 60, 3)
	if ok || wait.Round(time.Millisecond) != time.Second {
		t.Fatalf("sin fichas: ok=%v espera=%v", ok, wait)
	}
	if _, ok := l.Allow("b", 60, 3); !ok {
		t.Fatal("otra clave no debe verse afectada")
	}
	now = now.Add(time.Second)
	if _, ok := l.Allow("a", 60, 3); !ok {
		t.Fatal("la ficha no se repuso")
	}
}
