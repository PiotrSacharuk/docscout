package store

import (
	"context"
	"os"
	"testing"

	"github.com/PiotrSacharuk/docscout/internal/parser"
)

func TestSaveUpserts(test *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		if os.Getenv("CI") != "" {
			test.Fatal("DATABASE_URL is not set in CI")
		}
		test.Skip("DATABASE_URL is not set")
	}

	testContext := context.Background()
	store, err := New(testContext, databaseURL)
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(store.Close)

	const testPath = "test/upsert.md"
	test.Cleanup(func() { // cleanups run last-in, first-out
		if _, err := store.pool.Exec(testContext, "DELETE FROM documents WHERE path = $1", testPath); err != nil {
			test.Error(err)
		}
	})

	for _, title := range []string{"Old", "New"} {
		document := parser.Document{Title: title, Body: "text"}
		if err := store.Save(testContext, testPath, document); err != nil {
			test.Fatal(err)
		}
	}

	var rowCount int
	var savedTitle string
	err = store.pool.QueryRow(testContext,
		"SELECT count(*), max(title) FROM documents WHERE path = $1", testPath).Scan(&rowCount, &savedTitle)
	if err != nil {
		test.Fatal(err)
	}
	if rowCount != 1 || savedTitle != "New" {
		test.Errorf("count = %d, title = %q; want 1, New", rowCount, savedTitle)
	}
}
