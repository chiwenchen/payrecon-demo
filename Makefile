-include .env

POSTGRES_USER ?= payrecon
POSTGRES_PASSWORD ?= payrecon
POSTGRES_DB ?= payrecon
POSTGRES_PORT ?= 5432
export POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB POSTGRES_PORT

LOCAL_DATABASE_URL = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

# The golang-migrate CLI, built with only the pgx v5 driver. Keep the version in step with go.mod.
MIGRATE = go run -tags pgx5 github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1 \
	-path migrations -database "pgx5$(patsubst postgres%,%,$(LOCAL_DATABASE_URL))"

.PHONY: up down reset migrate-up migrate-down test integration check fmt-check vet

# Returns once /healthz answers 200.
up:
	docker compose up -d --build --wait

down:
	docker compose down

# Deletes all local data.
reset:
	docker compose down --volumes

migrate-up:
	@$(MIGRATE) up

# Rolls back one migration.
migrate-down:
	@$(MIGRATE) down 1

test:
	go test -race ./...

# Uses TEST_DATABASE_URL when it is set (CI); otherwise starts the compose Postgres.
integration:
ifdef TEST_DATABASE_URL
	go test -race -count=1 -tags=integration ./test/integration/...
else
	docker compose up -d --wait postgres
	TEST_DATABASE_URL="$(LOCAL_DATABASE_URL)" go test -race -count=1 -tags=integration ./test/integration/...
endif

check: fmt-check vet test

fmt-check:
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

vet:
	go vet ./...
	go vet -tags=integration ./...
