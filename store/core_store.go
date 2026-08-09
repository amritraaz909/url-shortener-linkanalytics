package store

import (
	"context"

	"github.com/amritraaz909/url-shortener-linkanalytics/types"
)

// CoreOperations is the business-logic contract consumed by handlers.
// Handlers only know about this interface, not about the db layer.
type CoreOperations interface {
	// Shorten validates the request and returns a mapping for it. created is
	// false when an existing auto-generated mapping was returned for an
	// already-shortened URL (idempotent path); true for any newly created
	// row (auto or custom alias).
	//
	// Errors: ErrInvalidURL, ErrInvalidAlias, ErrAliasTaken.
	Shorten(ctx context.Context, req types.ShortenRequest) (mapping *types.URLMapping, created bool, err error)

	// Resolve looks up the original URL for a short code.
	// Errors: ErrCodeNotFound.
	Resolve(ctx context.Context, code string) (*types.URLMapping, error)
}
