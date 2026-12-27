package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

func DecodeRequestBody(w http.ResponseWriter, r *http.Request, v any) *app_error.AppError {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(v); err != nil {
		return app_error.BadRequest(err, "invalid request body")
	}
	return nil
}
