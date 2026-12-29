package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/PiotrSacharuk/docscout/internal/fetch"
	"github.com/PiotrSacharuk/docscout/internal/parser"
	"github.com/PiotrSacharuk/docscout/internal/store"
)

const maxArchiveBytes = 300 << 20 // 300 MiB

func main() {
	documentsDir := flag.String("dir", ".", "local directory with Markdown files")
	archiveURL := flag.String("url", "", "ZIP archive to download instead of -dir")
	subDir := flag.String("subdir", ".", "documentation directory inside the archive")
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

	documents := os.DirFS(*documentsDir)
	if *archiveURL != "" {
		client := &http.Client{Timeout: 5 * time.Minute}
		archive, err := fetch.Archive(appContext, client, *archiveURL, maxArchiveBytes)
		if err != nil {
			log.Fatal(err)
		}
		documents, err = fs.Sub(archive, *subDir)
		if err != nil {
			log.Fatal(err)
		}

		// The closure gives the callback access to ctx and db.
		err = fs.WalkDir(documents, ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			extension := path.Ext(filePath)
			if entry.IsDir() || (extension != ".md" && extension != ".mdx") {
				return nil
			}
			return saveFile(appContext, documentStore, documents, filePath)
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}

// parses a single Markdown file and stores it
func saveFile(appContext context.Context, documentStore *store.Store, documents fs.FS, filePath string) error {
	file, err := documents.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	document, err := parser.Parse(file)
	if errors.Is(err, parser.ErrNoTitle) {
		log.Printf("skipping %s: %v", filePath, err)
		return nil
	}

	if err != nil {
		return fmt.Errorf("parse %s: %w", filePath, err)
	}

	return documentStore.Save(appContext, filePath, document)
}
