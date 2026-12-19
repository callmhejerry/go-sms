package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Status    int    `json:"status"`
	RequestID string `json:"request_id"`
}

func RespondWithError(w http.ResponseWriter, r *http.Request, err error) {
	var errResponse errorResponse

	if appErr, ok := errors.AsType[*app_error.AppError](err); ok {
		errResponse = errorResponse{
			Code:      appErr.Code,
			Message:   appErr.Message,
			Status:    appErr.Status,
			RequestID: RequestIDFromCtx(r.Context()),
		}
	} else {
		errResponse = errorResponse{
			Code:      app_error.INTERNAL_CODE,
			Message:   "internal server error",
			Status:    http.StatusInternalServerError,
			RequestID: RequestIDFromCtx(r.Context()),
		}
	}
	json.NewEncoder(w).Encode(errResponse)
}
