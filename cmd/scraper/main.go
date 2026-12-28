package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/PiotrSacharuk/docscout/internal/parser"
	"github.com/PiotrSacharuk/docscout/internal/store"
)

func main() {
	dir := flag.String("dir", ".", "directory with Markdown files")
	flag.Parse()

	ctx := context.Background()
	db, err := store.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// The closure gives the callback access to ctx and db.
	err = filepath.WalkDir(*dir, func(path string, d fs.DirEntry, err error) error {
		return saveFile(ctx, db, path, d, err)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// parses a single Markdown file and stores it
func saveFile(ctx context.Context, db *store.Store, path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	ext := filepath.Ext(path)
	if d.IsDir() || (ext != ".md" && ext != ".mdx") {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	doc, err := parser.Parse(f)
	if errors.Is(err, parser.ErrNoTitle) {
		log.Printf("skipping %s: %v", path, err)
		return nil
	}

	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}

	return db.Save(ctx, path, doc)
}
