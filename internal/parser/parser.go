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
func Parse(reader io.Reader) (Document, error) {
	content, err := io.ReadAll(reader)
	if err != nil {
		return Document{}, err
	}
	// Normalize Windows line endings.
	text := strings.ReplaceAll(string(content), "\r\n", "\n")

	afterOpening, hasOpening := strings.CutPrefix(text, "---\n")
	if !hasOpening {
		return Document{}, ErrNoTitle
	}
	header, body, hasClosing := strings.Cut(afterOpening, "\n---\n")
	if !hasClosing {
		return Document{}, ErrNoTitle
	}

	for _, line := range strings.Split(header, "\n") {
		if rawTitle, isTitleLine := strings.CutPrefix(line, "title:"); isTitleLine {
			title := strings.Trim(strings.TrimSpace(rawTitle), `"'`)
			if title != "" {
				return Document{Title: title, Body: strings.TrimSpace(body)}, nil
			}
		}
	}
	return Document{}, ErrNoTitle
}
