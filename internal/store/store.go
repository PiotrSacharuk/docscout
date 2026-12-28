package store

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PiotrSacharuk/docscout/internal/parser"
)

//go:embed schema.sql
var schema string

// Store wraps a PostgreSQL connection pool.
type Store struct {
	pool *pgxpool.Pool
}

// New connects to the db and applies the schema
func New(connectContext context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(connectContext, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if _, err := pool.Exec(connectContext, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Save inserts a document or updates the one with the same path.
func (store *Store) Save(queryContext context.Context, path string, document parser.Document) error {
	_, err := store.pool.Exec(queryContext, `
		INSERT INTO documents (path, title, body) VALUES ($1, $2, $3)
		ON CONFLICT (path) DO UPDATE
		SET title = EXCLUDED.title, body = EXCLUDED.body, updated_at = now()`,
		path, document.Title, document.Body)
	if err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	return nil
}

// Close releases all connections.
func (store *Store) Close() {
	store.pool.Close()
}
