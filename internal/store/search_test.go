package store

import (
	"context"
	"os"
	"testing"

	"github.com/PiotrSacharuk/docscout/internal/parser"
)

func TestSearch(test *testing.T) {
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

	const testPath = "test/search.md"
	test.Cleanup(func() {
		_, err := store.pool.Exec(testContext, "DELETE FROM documents WHERE path = $1", testPath)
		if err != nil {
			test.Error(err)
		}
	})

	// A made-up word cannot match real documents.
	document := parser.Document{Title: "Zyxquery", Body: "text"}
	if err := store.Save(testContext, testPath, document); err != nil {
		test.Fatal(err)
	}

	results, err := store.Search(testContext, "zyxquery")
	if err != nil {
		test.Fatal(err)
	}
	if len(results) != 1 || results[0].Path != testPath {
		test.Errorf("results = %+v", results)
	}
}
