package app_error

import "net/http"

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

func (a *AppError) Error() string {
	return a.Error()
}
