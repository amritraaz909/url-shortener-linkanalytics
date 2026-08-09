package store

import "errors"

// Domain-level sentinel errors, shared across the core and db layers so
// handlers can map them to HTTP status codes without knowing about pgx or SQL.
var (
	// ErrCodeNotFound is returned when no row matches a requested short code.
	ErrCodeNotFound = errors.New("store: code not found")

	// ErrAliasTaken is returned when a custom alias is already in use.
	ErrAliasTaken = errors.New("store: alias already taken")

	// ErrInvalidURL is returned when the submitted URL fails validation.
	ErrInvalidURL = errors.New("store: invalid url")

	// ErrInvalidAlias is returned when the submitted alias fails validation.
	ErrInvalidAlias = errors.New("store: invalid alias")
)
