.PHONY: test test-integration db-up db-down

DB_CONTAINER := url-shortener-test-db
DB_PORT := 5433
TEST_DATABASE_URL := postgres://postgres:test@localhost:$(DB_PORT)/urlshortener?sslmode=disable

# Unit tests only -- no docker required.
test:
	go test ./...

db-up:
	@docker rm -f $(DB_CONTAINER) >/dev/null 2>&1 || true
	docker run -d --name $(DB_CONTAINER) \
		-e POSTGRES_PASSWORD=test -e POSTGRES_DB=urlshortener \
		-p $(DB_PORT):5432 postgres:16-alpine >/dev/null
	@until docker exec $(DB_CONTAINER) pg_isready -U postgres >/dev/null 2>&1; do sleep 1; done
	docker exec -i $(DB_CONTAINER) psql -U postgres -d urlshortener \
		< database/migration/0001_create_urls_table.up.sql

db-down:
	@docker rm -f $(DB_CONTAINER) >/dev/null 2>&1 || true

# Provisions a throwaway Postgres, runs the integration suite against it,
# tears it down regardless of test outcome, and propagates the test exit code.
test-integration: db-up
	@TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -tags=integration ./... ; \
	status=$$?; \
	$(MAKE) db-down; \
	exit $$status
