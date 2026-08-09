# URL Shortener & Link Analytics

A small URL shortener with collision-free short codes, idempotent duplicate handling, custom
aliases, and basic hit-count analytics. Go + Gin + PostgreSQL (pgx).

## Features

- `POST /shorten` — shorten a URL, optionally with a custom alias
- `GET /{code}` — 301 redirect to the original URL, counting the hit
- Collision-free short codes (base62-encoded Postgres sequence)
- Idempotent: shortening the same URL twice (without an alias) returns the same code
- Custom aliases, with a 409 on conflict
- 404 for unknown codes
- `hit_count` tracked per code

Design rationale for each of these lives in [WRITE-UP.md](WRITE-UP.md).

## Prerequisites

- Go 1.25+
- PostgreSQL (a local instance, or Docker to run one disposably — see below)

## Setup

1. **Start Postgres and apply the schema.** Easiest via Docker:

   ```bash
   docker run -d --name url-shortener-db \
     -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=urlshortener \
     -p 5432:5432 postgres:16-alpine

   docker exec -i url-shortener-db psql -U postgres -d urlshortener \
     < database/migration/0001_create_urls_table.up.sql
   ```

   Or point at any existing Postgres instance and run the same migration file against it.

   Optionally load sample rows for manual testing: `database/seed.sql` (also applies with
   `docker exec -i ... psql ... < database/seed.sql`).

2. **Set environment variables.**

   | Variable | Required | Default | Description |
   |---|---|---|---|
   | `DATABASE_URL` | yes | — | Postgres connection string, e.g. `postgres://postgres:postgres@localhost:5432/urlshortener?sslmode=disable` |
   | `PORT` | no | `8080` | HTTP port to listen on |
   | `BASE_URL` | no | `http://localhost:$PORT` | Prefix used to build the `short_url` in responses (set this to your real host in any non-local deployment) |

3. **Run the server.**

   ```bash
   export DATABASE_URL="postgres://postgres:postgres@localhost:5432/urlshortener?sslmode=disable"
   go run .
   ```

   You should see `listening on :8080`.

## API

### `POST /shorten`

```bash
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/some/long/path"}'
```

```json
{"code":"1","short_url":"http://localhost:8080/1","original_url":"https://example.com/some/long/path"}
```

With a custom alias:

```bash
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/some/long/path","alias":"my-alias"}'
```

| Scenario | Status | Body |
|---|---|---|
| New URL (or new alias) | `201 Created` | the mapping |
| Same URL shortened again, no alias | `200 OK` | the **existing** mapping (idempotent) |
| Alias already taken | `409 Conflict` | `{"error": "alias already in use"}` |
| Invalid URL (not absolute http/https) | `400 Bad Request` | `{"error": "..."}` |
| Invalid alias (bad chars / length) | `400 Bad Request` | `{"error": "..."}` |

### `GET /{code}`

```bash
curl -i http://localhost:8080/1
```

| Scenario | Status |
|---|---|
| Known code | `301 Moved Permanently`, `Location: <original_url>`, `hit_count` incremented |
| Unknown code | `404 Not Found` |

## Testing

```bash
make test              # unit tests only, no docker required
make test-integration  # spins up a throwaway Postgres, runs the full suite, tears it down
```

`make test-integration` covers the shorten/redirect round trip, idempotent duplicate handling,
alias conflicts, 404s, hit-count accuracy, and a concurrency test asserting that many simultaneous
requests to shorten the same URL still converge on exactly one code/row.

## Project structure

```
config/                          # env-based config loading
constants/                       # shared constants (alphabet, limits)
types/                           # request/response/domain structs
store/                           # interfaces: CoreOperations, DBOperations
core/                            # business logic: validation, base62 encoding, idempotency
db/                              # postgres persistence (pgx)
webserver/                       # gin router + HTTP handlers
database/migration/              # SQL schema migrations (up/down)
database/seed.sql                # sample rows for manual testing
main.go                          # wiring + graceful shutdown
```
