package fetch

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

func Archive(requestContext context.Context, client *http.Client, archiveURL string, maxBytes int64) (*zip.Reader, error) {
	request, err := http.NewRequestWithContext(requestContext, http.MethodGet, archiveURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("User-Agent", "docscout")

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download: unexpected status %s", response.Status)
	}

	// read one extra byte to detect files over the limit
	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(content)) > maxBytes {
		return nil, fmt.Errorf("archive is larger than %d bytes", maxBytes)
	}
	return zip.NewReader(bytes.NewReader(content), int64(len(content)))
}
