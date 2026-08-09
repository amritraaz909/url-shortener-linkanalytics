package db

import (
	"context"

	"github.com/amritraaz909/url-shortener-linkanalytics/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DbParams holds the postgres connection pool and implements store.DBOperations.
type DbParams struct {
	Pool *pgxpool.Pool
}

// NewDb opens a pool against dsn and returns it as a store.DBOperations, so
// callers depend on the interface rather than this concrete type.
func NewDb(ctx context.Context, dsn string) (store.DBOperations, error) {
	pool, err := newPool(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &DbParams{Pool: pool}, nil
}

// Close releases all pooled connections. Safe to call once during shutdown.
func (d *DbParams) Close() {
	d.Pool.Close()
}
