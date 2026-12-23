-include .env

POSTGRES_USER ?= payrecon
POSTGRES_PASSWORD ?= payrecon
POSTGRES_DB ?= payrecon
POSTGRES_PORT ?= 5432
export POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB POSTGRES_PORT

LOCAL_DATABASE_URL = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: test integration check fmt-check vet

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
