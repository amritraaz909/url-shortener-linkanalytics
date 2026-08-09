package store

import (
	"context"

	"github.com/amritraaz909/url-shortener-linkanalytics/types"
)

// DBOperations is the persistence contract. The core layer depends on this
// interface, not on pgx directly, so business logic stays testable without a
// real database (fake/mock implementations satisfy this interface in tests).
type DBOperations interface {
	// GetByCode looks up a mapping by its short code (auto-generated or
	// custom alias). Returns ErrCodeNotFound if no row matches.
	GetByCode(ctx context.Context, code string) (*types.URLMapping, error)

	// GetAutoByOriginalURL looks up an existing auto-generated (non-alias)
	// mapping for a URL, used to make shortening idempotent. Returns
	// ErrCodeNotFound if none exists yet.
	GetAutoByOriginalURL(ctx context.Context, originalURL string) (*types.URLMapping, error)

	// NextShortCodeSeq returns the next value from the DB-level sequence
	// backing base62 code generation. Atomic across concurrent callers.
	NextShortCodeSeq(ctx context.Context) (int64, error)

	// InsertAuto inserts a new auto-generated mapping. If a concurrent
	// request already inserted a row for the same originalURL first (race on
	// the partial unique index), it returns that existing row instead of
	// erroring, with inserted=false.
	InsertAuto(ctx context.Context, code, originalURL string) (mapping *types.URLMapping, inserted bool, err error)

	// InsertCustomAlias inserts a new custom-alias mapping. Returns
	// ErrAliasTaken if the alias is already in use.
	InsertCustomAlias(ctx context.Context, alias, originalURL string) (*types.URLMapping, error)
}
