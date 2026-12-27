// Package ratelimit limita peticiones por clave con un cubo de fichas.
package ratelimit

import (
	"sync"
	"time"
)

const maxKeys = 50_000

type bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu  sync.Mutex
	m   map[string]bucket
	now func() time.Time
}

func New() *Limiter { return &Limiter{m: map[string]bucket{}, now: time.Now} }

// Allow gasta una ficha de key: se reponen perMinute por minuto hasta un máximo
// de burst. Si no quedan, indica cuánto esperar.
func (l *Limiter) Allow(key string, perMinute, burst int) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now, rate := l.now(), float64(perMinute)/float64(time.Minute)
	b, ok := l.m[key]
	if !ok {
		b = bucket{tokens: float64(burst), last: now}
		if len(l.m) >= maxKeys { // tope de memoria ante muchísimas IP distintas
			clear(l.m)
		}
	}
	b.tokens = min(float64(burst), b.tokens+float64(now.Sub(b.last))*rate)
	b.last = now
	if b.tokens < 1 {
		l.m[key] = b
		return time.Duration((1 - b.tokens) / rate), false
	}
	b.tokens--
	l.m[key] = b
	return 0, true
}
