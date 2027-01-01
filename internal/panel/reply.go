package panel

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"blobgate/internal/domain"
	"blobgate/internal/fault"
	"blobgate/internal/httpx"
)

func done(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// respond sends v, or the error if there was one.
func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, v)
}

// finish closes a write with no response body: it logs the change if it went well.
func finish(w http.ResponseWriter, status int, err error, msg string, args ...any) {
	if err != nil {
		fail(w, err)
		return
	}
	slog.Info(msg, args...)
	w.WriteHeader(status)
}

// mapSlice turns a list into its JSON shape; it never returns null.
func mapSlice[T, U any](in []T, fn func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, x := range in {
		out = append(out, fn(x))
	}
	return out
}

type httpError struct {
	status int
	msg    string
}

func (e httpError) Error() string { return e.msg }

func fail(w http.ResponseWriter, err error) {
	status, msg := message(err)
	httpx.Error(w, status, msg)
}

// message tells apart the errors the person can fix, which are shown as is.
func message(err error) (int, string) {
	var he httpError
	if errors.As(err, &he) {
		return he.status, he.msg
	}
	var rule fault.Rule
	if errors.As(err, &rule) {
		return http.StatusUnprocessableEntity, sentence(rule.Error())
	}
	if errors.Is(err, domain.ErrForbidden) {
		return http.StatusForbidden, "You do not have permission for this action."
	}
	status, msg := httpx.Status(err)
	return status, sentence(msg)
}

func sentence(s string) string { return strings.ToUpper(s[:1]) + s[1:] + "." }

func invalid(msg string) error { return httpError{http.StatusUnprocessableEntity, msg} }

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v)
	if err == nil {
		return true
	}
	if errors.Is(err, io.EOF) {
		err = errors.New("empty body")
	}
	slog.Debug("invalid JSON", "error", err)
	fail(w, httpError{http.StatusBadRequest, "Invalid data."})
	return false
}

func pathID(r *http.Request, name string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(name), 10, 64) // 0 does not exist: it ends in 404
	return n
}
