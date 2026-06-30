package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewConnectionPool(dsn string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database configuration string: %w", err)
	}

	// Optimize production connection boundaries
	config.MaxConns = 25
	config.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to build client execution context pool: %w", err)
	}

	// Verify live database interaction
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("database reachability confirmation failed: %w", err)
	}

	log.Println("Database connection pool established securely matching schema paths.")
	return pool, nil
}
