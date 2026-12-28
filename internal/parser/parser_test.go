package parser

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	f, err := os.Open("testdata/install.md")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	doc, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Installing Helm" {
		t.Errorf("title = %q", doc.Title)
	}
	if !strings.HasPrefix(doc.Body, "This guide") {
		t.Errorf("body = %q", doc.Body)
	}
}

func TestParseNoTitle(t *testing.T) {
	_, err := Parse(strings.NewReader("just text"))
	if !errors.Is(err, ErrNoTitle) {
		t.Errorf("err = %v, want ErrNoTitle", err)
	}
}
