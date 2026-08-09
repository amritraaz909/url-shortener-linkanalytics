package types

// Config holds all runtime configuration, sourced from environment variables.
// Kept flat and env-only (no YAML/TLS) for this exercise's scope.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

type ServerConfig struct {
	Addr string // e.g. ":8080"
	// BaseURL is prefixed onto codes when returning a full short URL, e.g.
	// "http://localhost:8080". Configurable so it's correct behind a proxy/host.
	BaseURL string
}

type DatabaseConfig struct {
	DSN string
}
