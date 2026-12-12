package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"todo/internal/config"
)

func PostgresConnect(ctx context.Context) (*pgxpool.Pool, error) {
	databaseUrl := config.GetEnv("DATABASE_URL")
	pool, err := pgxpool.New(ctx, databaseUrl)

	if err != nil {
		return nil, fmt.Errorf("Error to create Postgres pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("Error to connect to Postgres: %w", err)
	}

	return pool, nil
}
