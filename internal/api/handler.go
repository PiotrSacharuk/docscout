package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/PiotrSacharuk/docscout/internal/store"
)

type Searcher interface {
	Search(queryContext context.Context, query string) ([]store.SearchResult, error)
}

func NewHandler(searcher Searcher) http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", handleHealth)
	router.HandleFunc("GET /search", handleSearch(searcher))
	return router
}

func handleHealth(response http.ResponseWriter, _ *http.Request) {
	response.WriteHeader(http.StatusOK)
}

func handleSearch(searcher Searcher) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		query := strings.TrimSpace(request.URL.Query().Get("q"))
		if query == "" {
			http.Error(response, "missing query parameter q", http.StatusBadRequest)
			return
		}

		results, err := searcher.Search(request.Context(), query)
		if err != nil {
			log.Printf("search %q: %v", query, err)
			http.Error(response, "search failed", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(response).Encode(results); err != nil {
			log.Printf("write response: %v", err)
		}
	}
}
