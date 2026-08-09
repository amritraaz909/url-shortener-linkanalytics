package types

import "time"

// ShortenRequest is the decoded body of POST /shorten.
type ShortenRequest struct {
	URL   string `json:"url" binding:"required"`
	Alias string `json:"alias,omitempty"`
}

// ShortenResponse is the response body of POST /shorten.
type ShortenResponse struct {
	Code        string `json:"code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// URLMapping is the domain/persistence representation of a single row in urls.
type URLMapping struct {
	ID            int64
	Code          string
	OriginalURL   string
	IsCustomAlias bool
	HitCount      int64
	CreatedAt     time.Time
}
