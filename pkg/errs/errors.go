package errs

import "net/http"

// AppError is a structured application error with HTTP status code.
type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Sentinel errors used across layers.
var (
	ErrNotFound     = New(http.StatusNotFound, "resource not found")
	ErrUnauthorized = New(http.StatusUnauthorized, "unauthorized")
	ErrForbidden    = New(http.StatusForbidden, "forbidden access")
	ErrBadRequest   = New(http.StatusBadRequest, "bad request")
	ErrConflict     = New(http.StatusConflict, "resource already exists")
	ErrInternal     = New(http.StatusInternalServerError, "internal server error")
)
