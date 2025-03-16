package domain

import (
	"errors"
	"net/http"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalid      = errors.New("invalid")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrInUse        = errors.New("resource is in use")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func HTTPStatus(err error) (status int, message string) {
	if err == nil {
		return http.StatusOK, ""
	}
	var ve ValidationError
	if errors.As(err, &ve) {
		return http.StatusBadRequest, ve.Error()
	}
	if errors.Is(err, ErrNotFound) {
		return http.StatusNotFound, "not found"
	}
	if errors.Is(err, ErrConflict) {
		return http.StatusConflict, "conflict"
	}
	if errors.Is(err, ErrInvalid) {
		return http.StatusBadRequest, "invalid"
	}
	if errors.Is(err, ErrUnauthorized) {
		return http.StatusUnauthorized, "unauthorized"
	}
	if errors.Is(err, ErrForbidden) {
		return http.StatusForbidden, "forbidden"
	}
	if errors.Is(err, ErrInUse) {
		return http.StatusConflict, "cannot delete: resource is in use"
	}
	return http.StatusInternalServerError, "internal server error"
}
