package app_error

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
)

type Code int

const (
	InternalCode Code = iota
	NotFoundCode
	UnauthorizedCode
	InvalidCode
	ConflictCode
	FailedPreconditionCode
	UnavailableCode
	ForbiddenRequestCode
)

var ErrorCodeToConnectCode = map[Code]connect.Code{
	InvalidCode:            connect.CodeInvalidArgument,
	InternalCode:           connect.CodeInternal,
	UnavailableCode:        connect.CodeUnavailable,
	UnauthorizedCode:       connect.CodeUnauthenticated,
	NotFoundCode:           connect.CodeNotFound,
	ForbiddenRequestCode:   connect.CodePermissionDenied,
	ConflictCode:           connect.CodeAlreadyExists,
	FailedPreconditionCode: connect.CodeFailedPrecondition,
}

var ConnectCodeToErrorCode = map[connect.Code]Code{
	connect.CodeInvalidArgument:    InvalidCode,
	connect.CodeInternal:           InternalCode,
	connect.CodeUnavailable:        UnavailableCode,
	connect.CodeUnauthenticated:    UnauthorizedCode,
	connect.CodeNotFound:           NotFoundCode,
	connect.CodePermissionDenied:   ForbiddenRequestCode,
	connect.CodeAlreadyExists:      ConflictCode,
	connect.CodeFailedPrecondition: FailedPreconditionCode,
}

type AppError struct {
	Code        Code
	Reason      string
	ServiceName string
	Message     string
	Err         error
	details     map[string]string
}

func (a *AppError) Details() map[string]string {
	return a.details
}

func NewAppError(code Code, reason, serviceName, message string, err error) *AppError {
	return &AppError{
		Code:        code,
		Message:     message,
		Err:         err,
		Reason:      reason,
		ServiceName: serviceName,
	}
}

func Internal(err error, serviceName string) *AppError {
	return &AppError{
		Code:        InternalCode,
		Message:     "internal server error",
		Err:         err,
		Reason:      "INTERNAL_ERROR",
		ServiceName: serviceName,
	}
}

func Unauthorized() *AppError {
	return &AppError{
		Code:    UnauthorizedCode,
		Message: "unauthorized",
		Reason:  "UNAUTHORIZED",
	}
}

func BadRequest(err error, message string) *AppError {
	return &AppError{
		Code:    InvalidCode,
		Message: message,
		Err:     err,
		Reason:  "INVALID_REQUEST",
	}
}

func NotFound(err error, reason, message string) *AppError {
	return &AppError{
		Code:    NotFoundCode,
		Message: message,
		Err:     err,
		Reason:  reason,
	}
}

func ValidationError(details map[string]string) *AppError {
	return &AppError{
		Code:    InvalidCode,
		Message: "invalid inputs",
		Reason:  "VALIDATION_FAILED",
		Err:     nil,
		details: details,
	}
}

func (a *AppError) Error() string {
	if len(a.details) > 0 {
		fields := slices.Sorted(maps.Keys(a.details))
		return a.Reason + ": " + strings.Join(fields, ", ")
	}
	if a.Err == nil {
		return ""
	}
	return a.Reason + ": " + a.Err.Error()
}

func (a *AppError) Add(field, value string) {
	if a.details == nil {
		a.details = make(map[string]string)
	}
	a.details[field] = value
}

func (a *AppError) Unwrap() error {
	return a.Err
}

func ToConnectError(ctx context.Context, err error) error {
	if appErr, ok := errors.AsType[*AppError](err); ok {
		cErr := connect.NewError(ErrorCodeToConnectCode[appErr.Code], errors.New(appErr.Message))

		if errDetails, dErr := connect.NewErrorDetail(&errdetails.ErrorInfo{
			Reason:   appErr.Reason,
			Domain:   appErr.ServiceName,
			Metadata: appErr.details,
		}); dErr == nil {
			cErr.AddDetail(errDetails)
		}
		return cErr
	}
	switch {
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, context.Canceled)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeUnavailable, context.DeadlineExceeded)
	default:
		slog.ErrorContext(ctx, "unhandled error", "err", err)
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
}

func FromConnectError(err error) error {
	if cErr, ok := errors.AsType[*connect.Error](err); ok {
		for _, errDetails := range cErr.Details() {
			value, verr := errDetails.Value()
			if verr != nil {
				continue
			}
			switch errInfo := value.(type) {
			case *errdetails.ErrorInfo:
				return &AppError{
					Code:        ConnectCodeToErrorCode[cErr.Code()],
					details:     errInfo.Metadata,
					Reason:      errInfo.Reason,
					ServiceName: errInfo.Domain,
					Err:         cErr.Unwrap(),
					Message:     cErr.Message(),
				}
			}
		}

		// this will be other kind of connect err like contextDeadline, contextCancelled and any unhandled error
		return cErr
	}
	return err
}
