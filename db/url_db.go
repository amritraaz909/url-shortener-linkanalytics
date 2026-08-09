package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/amritraaz909/url-shortener-linkanalytics/store"
	"github.com/amritraaz909/url-shortener-linkanalytics/types"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const pgUniqueViolation = "23505"

func scanMapping(row pgx.Row) (*types.URLMapping, error) {
	var m types.URLMapping
	err := row.Scan(&m.ID, &m.Code, &m.OriginalURL, &m.IsCustomAlias, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrCodeNotFound
		}
		return nil, fmt.Errorf("db: scan mapping: %w", err)
	}
	return &m, nil
}

func (d *DbParams) GetByCode(ctx context.Context, code string) (*types.URLMapping, error) {
	row := d.Pool.QueryRow(ctx,
		`SELECT id, code, original_url, is_custom_alias, created_at FROM urls WHERE code = $1`,
		code,
	)
	return scanMapping(row)
}

func (d *DbParams) GetAutoByOriginalURL(ctx context.Context, originalURL string) (*types.URLMapping, error) {
	row := d.Pool.QueryRow(ctx,
		`SELECT id, code, original_url, is_custom_alias, created_at
		 FROM urls WHERE original_url = $1 AND is_custom_alias = FALSE`,
		originalURL,
	)
	return scanMapping(row)
}

func (d *DbParams) NextShortCodeSeq(ctx context.Context) (int64, error) {
	var next int64
	err := d.Pool.QueryRow(ctx, `SELECT nextval('short_code_seq')`).Scan(&next)
	if err != nil {
		return 0, fmt.Errorf("db: next short code seq: %w", err)
	}
	return next, nil
}

// InsertAuto inserts a new auto-generated mapping. It relies on the partial
// unique index on (original_url) WHERE is_custom_alias = FALSE to make the
// "return same code for the same URL" guarantee race-safe: if a concurrent
// request already inserted a row for this URL, ON CONFLICT DO NOTHING makes
// this insert a no-op, and we fall back to reading the winning row. The
// sequence value consumed here is simply left unused, which is harmless.
func (d *DbParams) InsertAuto(ctx context.Context, code, originalURL string) (*types.URLMapping, bool, error) {
	row := d.Pool.QueryRow(ctx,
		`INSERT INTO urls (code, original_url, is_custom_alias)
		 VALUES ($1, $2, FALSE)
		 ON CONFLICT (original_url) WHERE is_custom_alias = FALSE DO NOTHING
		 RETURNING id, code, original_url, is_custom_alias, created_at`,
		code, originalURL,
	)
	mapping, err := scanMapping(row)
	if err == nil {
		return mapping, true, nil
	}
	if !errors.Is(err, store.ErrCodeNotFound) {
		return nil, false, err
	}

	// Insert was a no-op (conflict): another request won the race. Read its row.
	existing, err := d.GetAutoByOriginalURL(ctx, originalURL)
	if err != nil {
		return nil, false, err
	}
	return existing, false, nil
}

func (d *DbParams) InsertCustomAlias(ctx context.Context, alias, originalURL string) (*types.URLMapping, error) {
	row := d.Pool.QueryRow(ctx,
		`INSERT INTO urls (code, original_url, is_custom_alias)
		 VALUES ($1, $2, TRUE)
		 RETURNING id, code, original_url, is_custom_alias, created_at`,
		alias, originalURL,
	)
	mapping, err := scanMapping(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return nil, store.ErrAliasTaken
		}
		if errors.Is(err, store.ErrCodeNotFound) {
			// RETURNING always yields a row on a successful insert; ErrCodeNotFound
			// here would only mean the driver reported zero rows unexpectedly.
			return nil, fmt.Errorf("db: insert custom alias returned no row")
		}
		return nil, err
	}
	return mapping, nil
}
