package parser

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParse(test *testing.T) {
	file, err := os.Open("testdata/install.md")
	if err != nil {
		test.Fatal(err)
	}
	defer file.Close()

	document, err := Parse(file)
	if err != nil {
		test.Fatal(err)
	}
	if document.Title != "Installing Helm" {
		test.Errorf("title = %q", document.Title)
	}
	if !strings.HasPrefix(document.Body, "This guide") {
		test.Errorf("body = %q", document.Body)
	}
}

func TestParseNoTitle(t *testing.T) {
	_, err := Parse(strings.NewReader("just text"))
	if !errors.Is(err, ErrNoTitle) {
		t.Errorf("err = %v, want ErrNoTitle", err)
	}
}
