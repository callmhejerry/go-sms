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

func NewLocalUploadProvider(uploadFolder string) UploadProvider {
	return &LocalUploadProvider{uploadFolder: uploadFolder}
}

func (p *LocalUploadProvider) UploadFile(
	_ context.Context,
	file io.Reader, destinationPath string,
) (string, error) {
	destinationFilePath := filepath.Join(p.uploadFolder, destinationPath)

	dir := filepath.Dir(destinationFilePath)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", app_error.Internal(err, "gateway")
	}
	destinationFile, err := os.Create(destinationFilePath)
	if err != nil {
		return "", app_error.Internal(err, "gateway")
	}

	if _, err = io.Copy(destinationFile, file); err != nil {
		return "", app_error.Internal(err, "gateway")
	}
	return fmt.Sprintf("http://%s:%d/%s", p.host, p.port, destinationFilePath), nil
}

func (p *LocalUploadProvider) DeleteFile(ctx context.Context, destinationPath string) error {
	destinationFilePath := filepath.Join(p.uploadFolder, destinationPath)
	if err := os.Remove(destinationFilePath); err != nil {
		return app_error.Internal(err, "gateway")
	}
	return nil
}
