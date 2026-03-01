package processor

import (
	"context"
	"fmt"
	"os"
)

// uploadFile opens a local file and uploads it to storage.
func uploadFile(ctx context.Context, s Storage, key, filePath, contentType string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("uploadFile open=%s: %w", filePath, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("uploadFile stat=%s: %w", filePath, err)
	}

	return s.Upload(ctx, key, f, info.Size(), contentType)
}
