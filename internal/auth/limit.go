package auth

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// Limiter cuenta intentos fallidos por clave dentro de una ventana.
type Limiter struct {
	mu     sync.Mutex
	window time.Duration
	m      map[string]*attempts
	now    func() time.Time
}

type attempts struct {
	n     int
	until time.Time
}

func NewLimiter(window time.Duration) *Limiter {
	return &Limiter{window: window, m: map[string]*attempts{}, now: time.Now}
}

// Take reserva un intento antes de comprobar la contraseña, de modo que las
// peticiones simultáneas también cuentan.
func (l *Limiter) Take(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.m) > 10000 {
		for k, a := range l.m {
			if now.After(a.until) {
				delete(l.m, k)
			}
		}
	}
	a := l.m[key]
	if a == nil || now.After(a.until) {
		a = &attempts{until: now.Add(l.window)}
		l.m[key] = a
	}
	if a.n >= max {
		return false
	}
	a.n++
	return true
}

// Refund devuelve un intento que resultó correcto.
func (l *Limiter) Refund(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if a := l.m[key]; a != nil && a.n > 0 {
		a.n--
	}
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}

// ClientIP devuelve la IP del cliente. Solo atiende a X-Forwarded-For si la
// conexión viene de un proxy de confianza, y lo recorre de derecha a izquierda.
func ClientIP(r *http.Request, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	ip = ip.Unmap().WithZone("")
	isTrusted := func(a netip.Addr) bool {
		for _, p := range trusted {
			if p.Contains(a) {
				return true
			}
		}
		return false
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0 && isTrusted(ip); i-- {
		next, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		ip = next.Unmap().WithZone("")
	}
	if ip.Is6() { // una conexión doméstica IPv6 suele tener un /64 entero
		p, _ := ip.Prefix(64)
		return p.String()
	}
	return ip.String()
}
