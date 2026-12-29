package main

import (
	"fmt"
	"path/filepath"
)

func documentPath(rootDir string, filePath string) (string, error) {
	relativePath, err := filepath.Rel(rootDir, filePath)
	if err != nil {
		return "", fmt.Errorf("relative path of %s: %w", filePath, err)
	}
	return filepath.ToSlash(relativePath), nil
}
