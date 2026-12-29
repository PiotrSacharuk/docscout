package main

import "testing"

func TestDocumentPath(test *testing.T) {
	got, err := documentPath("some/docs", "some/docs/intro/install.md")
	if err != nil {
		test.Fatal(err)
	}
	if want := "intro/install.md"; got != want {
		test.Errorf("path = %q, want %q", got, want)
	}
}
