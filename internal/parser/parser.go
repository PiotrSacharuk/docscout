// Package parser extracts data from Markdown documentation files.
package parser

import (
	"errors"
	"io"
	"strings"
)

// ErrNoTitle is returned when the front matter has no title.
var ErrNoTitle = errors.New("document has no title")

// Document is a single parsed documentation page.
type Document struct {
	Title string
	Body  string
}

// Parse reads a Markdown file with front matter.
func Parse(r io.Reader) (Document, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return Document{}, err
	}
	// Normalize Windows line endings.
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")

	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return Document{}, ErrNoTitle
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return Document{}, ErrNoTitle
	}

	for _, line := range strings.Split(header, "\n") {
		if value, ok := strings.CutPrefix(line, "title:"); ok {
			title := strings.Trim(strings.TrimSpace(value), `"'`)
			if title != "" {
				return Document{Title: title, Body: strings.TrimSpace(body)}, nil
			}
		}
	}
	return Document{}, ErrNoTitle
}
