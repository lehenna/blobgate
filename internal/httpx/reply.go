// Package httpx is what the three servers share: the API, the panel and the CDNs.
package httpx

import (
	"context"
	"encoding/json"
	"net/http"
)

// JSON answers with v. JSON responses are never cached.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error answers with an error message.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// Fail turns err into its status and message and answers with them.
func Fail(w http.ResponseWriter, err error) {
	status, msg := Status(err)
	Error(w, status, msg)
}

type Pinger interface {
	Ping(ctx context.Context) error
}

// Health answers 200 when the database is available.
func Health(db Pinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}
