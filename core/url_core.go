package core

import (
	"context"
	"errors"
	"net/url"
	"regexp"

	"github.com/amritraaz909/url-shortener-linkanalytics/constants"
	"github.com/amritraaz909/url-shortener-linkanalytics/store"
	"github.com/amritraaz909/url-shortener-linkanalytics/types"
)

var aliasPattern = regexp.MustCompile(constants.CustomAliasPattern)

// Shorten validates the request, then follows one of two paths:
//   - Custom alias: always inserted as a new row; ErrAliasTaken on conflict.
//   - Auto-generated: idempotent -- an existing auto mapping for the same
//     URL is reused (created=false) rather than minting a new code.
func (c *CoreParams) Shorten(ctx context.Context, req types.ShortenRequest) (*types.URLMapping, bool, error) {
	normalizedURL, err := validateURL(req.URL)
	if err != nil {
		return nil, false, err
	}

	if req.Alias != "" {
		if err := validateAlias(req.Alias); err != nil {
			return nil, false, err
		}
		mapping, err := c.Db.InsertCustomAlias(ctx, req.Alias, normalizedURL)
		if err != nil {
			return nil, false, err
		}
		return mapping, true, nil
	}

	if existing, err := c.Db.GetAutoByOriginalURL(ctx, normalizedURL); err == nil {
		return existing, false, nil
	} else if !errors.Is(err, store.ErrCodeNotFound) {
		return nil, false, err
	}

	seq, err := c.Db.NextShortCodeSeq(ctx)
	if err != nil {
		return nil, false, err
	}
	code := encodeBase62(seq)

	mapping, inserted, err := c.Db.InsertAuto(ctx, code, normalizedURL)
	if err != nil {
		return nil, false, err
	}
	return mapping, inserted, nil
}

// Resolve looks up a code's mapping and, as a side effect, counts the hit.
func (c *CoreParams) Resolve(ctx context.Context, code string) (*types.URLMapping, error) {
	if code == "" {
		return nil, store.ErrCodeNotFound
	}
	return c.Db.IncrementHitCount(ctx, code)
}

// validateURL requires an absolute http(s) URL with a non-empty host. It
// returns the parsed URL's canonical string form so equivalent inputs (e.g.
// differing only in an already-encoded path) normalize consistently.
func validateURL(raw string) (string, error) {
	if raw == "" {
		return "", store.ErrInvalidURL
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", store.ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", store.ErrInvalidURL
	}
	if u.Host == "" {
		return "", store.ErrInvalidURL
	}
	return u.String(), nil
}

func validateAlias(alias string) error {
	if len(alias) < constants.CustomAliasMinLen || len(alias) > constants.CustomAliasMaxLen {
		return store.ErrInvalidAlias
	}
	if !aliasPattern.MatchString(alias) {
		return store.ErrInvalidAlias
	}
	return nil
}
