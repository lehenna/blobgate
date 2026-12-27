package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"blobgate/internal/access"
	"blobgate/internal/domain"
	"blobgate/internal/objects"
)

// Status traduce un error a código HTTP y mensaje seguro para el cliente.
func Status(err error) (int, string) {
	switch {
	case errors.Is(err, objects.ErrNotFound), errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, domain.ErrForbidden.Error()
	case errors.Is(err, access.ErrBadPath), errors.Is(err, access.ErrBadPrefix):
		return http.StatusBadRequest, access.ErrBadPath.Error()
	case errors.Is(err, objects.ErrRange):
		return http.StatusRequestedRangeNotSatisfiable, objects.ErrRange.Error()
	case errors.Is(err, objects.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, objects.ErrTooLarge.Error()
	case errors.Is(err, objects.ErrBusy):
		return http.StatusServiceUnavailable, objects.ErrBusy.Error()
	case errors.Is(err, objects.ErrBody), errors.Is(err, context.Canceled):
		return http.StatusBadRequest, objects.ErrBody.Error()
	}
	slog.Error("operation failed", "error", err)
	if errors.Is(err, objects.ErrUpstream) {
		return http.StatusBadGateway, objects.ErrUpstream.Error()
	}
	return http.StatusInternalServerError, "internal error"
}
