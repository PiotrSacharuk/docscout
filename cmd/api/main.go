package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/PiotrSacharuk/docscout/internal/api"
	"github.com/PiotrSacharuk/docscout/internal/store"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	documentStore, err := store.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer documentStore.Close()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.NewHandler(documentStore),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
