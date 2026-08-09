package config

import (
	"fmt"
	"os"

	"github.com/amritraaz909/url-shortener-linkanalytics/constants"
	"github.com/amritraaz909/url-shortener-linkanalytics/types"
)

// Load reads configuration from environment variables and validates it.
// DATABASE_URL is required; PORT and BASE_URL fall back to sane defaults.
func Load() (*types.Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = constants.DefaultServerPort
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:" + port
	}

	return &types.Config{
		Server: types.ServerConfig{
			Addr:    ":" + port,
			BaseURL: baseURL,
		},
		Database: types.DatabaseConfig{
			DSN: dsn,
		},
	}, nil
}
