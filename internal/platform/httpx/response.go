package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

var errorCodeToHttpStatus = map[app_error.Code]int{
	app_error.InvalidCode:            http.StatusBadRequest,
	app_error.InternalCode:           http.StatusInternalServerError,
	app_error.UnavailableCode:        http.StatusServiceUnavailable,
	app_error.UnauthorizedCode:       http.StatusUnauthorized,
	app_error.NotFoundCode:           http.StatusNotFound,
	app_error.ForbiddenRequestCode:   http.StatusForbidden,
	app_error.ConflictCode:           http.StatusConflict,
	app_error.FailedPreconditionCode: http.StatusPreconditionFailed,
}

type errorResponse struct {
	Reason    string            `json:"reason"`
	Message   string            `json:"message"`
	Status    int               `json:"status"`
	RequestID string            `json:"request_id"`
	Details   map[string]string `json:"details,omitempty"`
}

type successResponse struct {
	Data any `json:"data"`
}

func RespondWithError(w http.ResponseWriter, r *http.Request, err error) {
	var errResponse errorResponse

	var appErr *app_error.AppError
	var cErr *connect.Error

	if logContext, ok := r.Context().Value(LogContextKey).(*LogContext); ok {
		logContext.err = errors.Unwrap(err)
	}

	switch {
	case errors.As(err, &appErr):

		errResponse = errorResponse{
			Reason:    appErr.Reason,
			Message:   appErr.Message,
			Status:    errorCodeToHttpStatus[appErr.Code],
			RequestID: RequestIDFromCtx(r.Context()),
			Details:   appErr.Details(),
		}
	case errors.As(err, &cErr):
		status := errorCodeToHttpStatus[app_error.ConnectCodeToErrorCode[cErr.Code()]]
		reason := "INTERNAL_ERROR"

		errResponse = errorResponse{
			Reason:    reason,
			Message:   "internal server error",
			Status:    status,
			RequestID: RequestIDFromCtx(r.Context()),
		}
	default:
		errResponse = errorResponse{
			Reason:    "INTERNAL_ERROR",
			Message:   "internal server error",
			Status:    http.StatusInternalServerError,
			RequestID: RequestIDFromCtx(r.Context()),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errResponse.Status)
	json.NewEncoder(w).Encode(errResponse)
}

func Respond(w http.ResponseWriter, status int, data any) error {
	resonse := successResponse{Data: data}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(resonse)
}
