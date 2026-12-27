package upload_provider

import (
	"context"
	"io"
)

type UploadProvider interface {
	UploadFile(
		_ context.Context,
		file io.Reader, destinationPath string,
	) (string, error)
}
