package fetch

import (
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArchive(test *testing.T) {
	var buffer bytes.Buffer
	zipWriter := zip.NewWriter(&buffer)
	fileWriter, err := zipWriter.Create("docs/install.md")
	if err != nil {
		test.Fatal(err)
	}
	if _, err := fileWriter.Write([]byte("content")); err != nil {
		test.Fatal(err)
	}
	if err := zipWriter.Close(); err != nil {
		test.Fatal(err)
	}

	testCases := []struct {
		name      string
		status    int
		maxBytes  int64
		wantError bool
	}{
		{"success", http.StatusOK, 1024, false},
		{"not found", http.StatusNotFound, 1024, true},
		{"too large", http.StatusOK, 10, true},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(subtest *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
				response.WriteHeader(testCase.status)
				response.Write(buffer.Bytes())
			}))
			defer server.Close()

			archive, err := Archive(context.Background(), server.Client(), server.URL, testCase.maxBytes)
			if (err != nil) != testCase.wantError {
				subtest.Fatalf("error = %v, want error = %v", err, testCase.wantError)
			}
			if testCase.wantError {
				return
			}
			if _, err := fs.Stat(archive, "docs/install.md"); err != nil {
				subtest.Error(err)
			}
		})
	}
}
