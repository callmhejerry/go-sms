package upload_provider

import (
	"context"
	"io"
)

type UploadProvider interface {
	UploadFile(
		ctx context.Context,
		file io.Reader, storageKey string,
	) (string, error)

	DeleteFile(ctx context.Context, storageKey string) error
}
