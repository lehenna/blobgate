// Package httpx es lo que comparten los tres servidores: la API, el panel y los CDN.
package httpx

import (
	"context"
	"encoding/json"
	"net/http"
)

// JSON responde con v. Las respuestas JSON nunca se guardan en caché.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error responde con un mensaje de error.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// Fail traduce err a su código y mensaje y responde con ellos.
func Fail(w http.ResponseWriter, err error) {
	status, msg := Status(err)
	Error(w, status, msg)
}

type Pinger interface {
	Ping(ctx context.Context) error
}

// Health responde 200 si la base de datos está disponible.
func Health(db Pinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}
