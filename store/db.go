package store

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ibrahim-baatiah/go-todo/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectToDatabase(cfg config.Config) (*pgxpool.Pool, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Connected to the database successfully!")
	if err = CreateTables(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("Faoled to create table: %w", err)
	}
	log.Println("Successuly created the tables")

	return pool, nil
}
