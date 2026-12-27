package upload_provider

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

type LocalUploadProvider struct {
	uploadFolder string
	host         string
	port         int
}

func NewLocalUploadProvider(uploadFolder string) *LocalUploadProvider {
	return &LocalUploadProvider{uploadFolder: uploadFolder}
}

func (p *LocalUploadProvider) UploadFile(
	_ context.Context,
	file io.Reader, destinationPath string,
) (string, error) {
	destinationFileName := filepath.Join(p.uploadFolder, destinationPath)
	destinationFile, err := os.Open(destinationFileName)
	if err != nil {
		return "", app_error.Internal(err, "gateway")
	}

	if _, err = io.Copy(destinationFile, file); err != nil {
		return "", app_error.Internal(err, "gateway")
	}
	return fmt.Sprintf("http://%s:%d/uploads/%s", p.host, p.port, destinationFileName), nil
}
