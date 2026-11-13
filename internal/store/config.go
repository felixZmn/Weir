package store

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DSNFromEnv reads DATABASE_URL or WEIR_DATABASE_URL.
func DSNFromEnv() (string, error) {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v, nil
	}
	if v := os.Getenv("WEIR_DATABASE_URL"); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("DATABASE_URL or WEIR_DATABASE_URL not set")
}

// NewPool creates a pgx pool from DSN.
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, dsn)
}
