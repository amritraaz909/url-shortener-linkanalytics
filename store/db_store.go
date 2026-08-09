package store

import (
	"context"

	"github.com/amritraaz909/url-shortener-linkanalytics/types"
)

// DBOperations is the persistence contract. The core layer depends on this
// interface, not on pgx directly, so business logic stays testable without a
// real database (fake/mock implementations satisfy this interface in tests).
type DBOperations interface {
	// IncrementHitCount atomically records a hit for a short code (auto-
	// generated or custom alias) and returns the resulting mapping, via a
	// single UPDATE...RETURNING. This is the sole "look up by code" path, so
	// every resolution is counted exactly once -- there is no separate
	// read-then-write window for concurrent hits to race in. Returns
	// ErrCodeNotFound if no row matches.
	IncrementHitCount(ctx context.Context, code string) (*types.URLMapping, error)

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
