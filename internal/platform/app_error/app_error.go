package app_error

import (
	"maps"
	"net/http"
	"slices"
	"strings"
)

const (
	INTERNAL_CODE   = "INTERNAL"
	VALIDATION_CODE = "VALIDATION_FAILED"
	NOT_FOUND_CODE  = "NOT_FOUND"
	CONFICT_CODE    = "CONFLICT"
)

type AppError struct {
	Code    string
	Message string
	Status  int
	Err     error
	Errors  map[string]string
}

func NewAppError(code, message string, status int, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Err:     err,
	}
}

func Internal(err error) *AppError {
	return &AppError{
		Code:    INTERNAL_CODE,
		Message: "internal server error",
		Status:  http.StatusInternalServerError,
		Err:     err,
	}
}

func NotFound(err error, message string) *AppError {
	return &AppError{
		Code:    NOT_FOUND_CODE,
		Message: message,
		Status:  http.StatusNotFound,
		Err:     err,
	}
}

func ValidationError(errors map[string]string) *AppError {
	return &AppError{
		Code:    VALIDATION_CODE,
		Message: "invalid inputs",
		Status:  http.StatusUnprocessableEntity,
		Err:     nil,
		Errors:  errors,
	}
}

func (a *AppError) Error() string {
	if len(a.Errors) > 0 {
		fields := slices.Sorted(maps.Keys(a.Errors))
		return "invalid input: " + strings.Join(fields, ", ")
	}
	return a.Err.Error()
}

func (a *AppError) Add(field, value string) {
	if a.Errors == nil {
		a.Errors = make(map[string]string)
	}
	a.Errors[field] = value
}
