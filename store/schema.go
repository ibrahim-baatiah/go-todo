package store

import (
	"context"
	_ "embed"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

func CreateTables(ctx context.Context, pool *pgxpool.Pool) error {
	log.Printf("schema SQL (%d bytes):\n%s", len(schema), schema)
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}
	log.Println("Tables created successfully!")
	return nil
}
