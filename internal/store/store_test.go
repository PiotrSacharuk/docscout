package store

import (
	"context"
	"os"
	"testing"

	"github.com/PiotrSacharuk/docscout/internal/parser"
)

func TestSaveUpserts(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("DATABASE_URL is not set in CI")
		}
		t.Skip("DATABASE_URL is not set")
	}

	ctx := context.Background()
	s, err := New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)

	const path = "test/upsert.md"
	t.Cleanup(func() { // cleanups run last-in, first-out
		if _, err := s.pool.Exec(ctx, "DELETE FROM documents WHERE path = $1", path); err != nil {
			t.Error(err)
		}
	})

	for _, title := range []string{"Old", "New"} {
		if err := s.Save(ctx, path, parser.Document{Title: title, Body: "text"}); err != nil {
			t.Fatal(err)
		}
	}

	var count int
	var title string
	err = s.pool.QueryRow(ctx,
		"SELECT count(*), max(title) FROM documents WHERE path = $1", path).Scan(&count, &title)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || title != "New" {
		t.Errorf("count = %d, title = %q; want 1, New", count, title)
	}
}
