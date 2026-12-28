package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/PiotrSacharuk/docscout/internal/parser"
)

func main() {
	dir := flag.String("dir", ".", "directory with Markdown files")
	flag.Parse()

	if err := filepath.WalkDir(*dir, printTitle); err != nil {
		log.Fatal(err)
	}
}

func printTitle(path string, d fs.DirEntry, err error) error {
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

	fmt.Println(doc.Title)
	return nil
}
