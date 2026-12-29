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
	documentsDir := flag.String("dir", ".", "directory with Markdown files")
	flag.Parse()

	appContext := context.Background()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	documentStore, err := store.New(appContext, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer documentStore.Close()

	// The closure gives the callback access to ctx and db.
	err = filepath.WalkDir(*documentsDir, func(path string, entry fs.DirEntry, walkErr error) error {
		return saveFile(appContext, documentStore, *documentsDir, path, entry, walkErr)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// parses a single Markdown file and stores it
func saveFile(appContext context.Context, documentStore *store.Store, rootDir string, path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}

	extension := filepath.Ext(path)
	if entry.IsDir() || (extension != ".md" && extension != ".mdx") {
		return nil
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	document, err := parser.Parse(file)
	if errors.Is(err, parser.ErrNoTitle) {
		log.Printf("skipping %s: %v", path, err)
		return nil
	}

	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}

	key, err := documentPath(rootDir, path)
	if err != nil {
		return err
	}

	return documentStore.Save(appContext, key, document)
}
