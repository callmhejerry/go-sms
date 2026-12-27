package upload_service

import (
	"mime"
	"net/http"
	"slices"
	"strings"

	upload_provider "github.com/callmhejerry/go-sms/internal/gateway/services/upload/providers"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

const (
	MaxFileSize = 2 << 20
)

type UploadService struct {
	provider upload_provider.UploadProvider
}

func NewUploadService(provider upload_provider.UploadProvider) *UploadService {
	return &UploadService{provider: provider}
}

var ValidFileType = []string{"jpeg", "jpg", "png", "pdf"}

func (h *UploadService) UploadFile(
	r *http.Request,
	maxFileSize int64,
	validFileTypes []string,
	filePath func(string) string,
) (string, error) {
	if err := r.ParseMultipartForm(int64(maxFileSize)); err != nil {
		return "", app_error.NewAppError(app_error.InvalidCode, "FILE_EXCEEDED_MAX_SIZE", "gateway", "file execeeded the maximum size of 2mb", err)
	}
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		return "", app_error.BadRequest(err, "file is missing")
	}
	defer file.Close()

	mediaType, _, err := mime.ParseMediaType(fileHeader.Filename)
	if err != nil {
		return "", app_error.BadRequest(err, "invalid mime type")
	}
	fileExt := strings.Split(mediaType, "/")[1]
	if !slices.Contains(validFileTypes, fileExt) {
		return "", app_error.BadRequest(err, "invalid file extension. Accepted file extension: "+strings.Join(validFileTypes, ", "))
	}

	destinationFilePath := filePath(fileExt)

	return h.provider.UploadFile(r.Context(), file, destinationFilePath)
}
