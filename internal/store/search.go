package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type SearchResult struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

// Search returns up to 10 documents, best matches first.
func (store *Store) Search(queryContext context.Context, query string) ([]SearchResult, error) {
	rows, err := store.pool.Query(queryContext, `
		SELECT path, title
		FROM documents, websearch_to_tsquery('english', $1) AS search_query
		WHERE search @@ search_query
		ORDER BY ts_rank(search, search_query) DESC, path
		LIMIT 10`, query)
	if err != nil {
		return nil, fmt.Errorf("query documents: %w", err)
	}
	results, err := pgx.CollectRows(rows, pgx.RowToStructByName[SearchResult])
	if err != nil {
		return nil, fmt.Errorf("read results: %w", err)
	}
	return results, nil
}
