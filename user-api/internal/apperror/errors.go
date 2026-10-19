package apperror

import (
	"context"
	"errors"
	"net/http"

	"github.com/zeromicro/go-zero/core/logc"
)

// Error is a public HTTP error carrying an HTTP status and a safe message.
// Only explicitly public errors expose messages; unexpected errors are logged
// and returned as a generic 500.
type Error struct {
	Status  int
	Message string
}

type response struct {
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

var (
	ErrInvalidInput = &Error{http.StatusBadRequest, "invalid input"}
	ErrUnauthorized = &Error{http.StatusUnauthorized, "unauthorized"}
	ErrForbidden    = &Error{http.StatusForbidden, "forbidden"}
	ErrNotFound     = &Error{http.StatusNotFound, "not found"}
)

// Handler maps an error to an HTTP status and response body. Public errors
// (4xx) return their message; everything else is logged and hidden.
func Handler(ctx context.Context, err error) (int, any) {
	var public *Error
	if errors.As(err, &public) && public.Status >= 400 && public.Status < 500 {
		return public.Status, response{Message: public.Message}
	}
	logc.Error(ctx, err)
	return http.StatusInternalServerError, response{Message: "internal error"}
}
