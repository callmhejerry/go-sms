package upload_service

import (
	"context"
	"fmt"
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

type UploadFileResult struct {
	StorageKey      string
	FileExt         string
	URL             string
	StorageProvider string
	FileName        string
	FileSize        int64
}

func (h *UploadService) UploadFile(
	r *http.Request,
	maxFileSize int64,
	validFileTypes []string,
	storageKey string,
) (*UploadFileResult, error) {
	if err := r.ParseMultipartForm(int64(maxFileSize)); err != nil {
		return nil, app_error.NewAppError(app_error.InvalidCode, "FILE_EXCEEDED_MAX_SIZE", "gateway", "file execeeded the maximum size of 2mb", err)
	}
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		return nil, app_error.BadRequest(err, "file is missing")
	}
	defer file.Close()

	mediaType, _, err := mime.ParseMediaType(fileHeader.Header.Get("Content-Type"))
	if err != nil {
		return nil, app_error.BadRequest(err, "invalid mime type")
	}
	fileExt := strings.Split(mediaType, "/")[1]
	if !slices.Contains(validFileTypes, fileExt) {
		return nil, app_error.BadRequest(err, "invalid file extension. Accepted file extension: "+strings.Join(validFileTypes, ", "))
	}

	destinationFilePath := fmt.Sprintf("%s.%s", storageKey, fileExt)

	url, err := h.provider.UploadFile(r.Context(), file, destinationFilePath)
	if err != nil {
		return nil, err
	}

	result := UploadFileResult{
		StorageKey: storageKey,
		FileExt:    fileExt,
		URL:        url,
		FileName:   fileHeader.Filename,
		FileSize:   fileHeader.Size,
	}

	switch h.provider.(type) {
	case *upload_provider.LocalUploadProvider:
		result.StorageProvider = "local"
	}

	return &result, nil
}

func (h *UploadService) DeleteFile(
	ctx context.Context,
	storageKey string,
	fileExt string,
) error {
	filePath := fmt.Sprintf("%s.%s", storageKey, fileExt)
	return h.provider.DeleteFile(ctx, filePath)
}
