.PHONY: help run dev build test lint fmt tidy migrate-up migrate-down docker-up docker-down docker-build clean install-air feature swagger-gen

# Default database URL for local migrate (override: make migrate-up DATABASE_URL=...)
DATABASE_URL ?= postgres://app:app@localhost:5432/app?sslmode=disable

# Env for local API (shared by run / dev)
RUN_ENV := HTTP_PORT=8080 \
	POSTGRES_HOST=localhost POSTGRES_PORT=5432 POSTGRES_USER=app POSTGRES_PASSWORD=app POSTGRES_DB=app \
	REDIS_ADDR=localhost:6379

help:
	@echo "Targets:"
	@echo "  run            - build and run ./bin/api (same env as below)"
	@echo "  dev            - hot reload with air (needs: make install-air)"
	@echo "  feature name=x - scaffold a feature (scripts/new-feature.sh)"
	@echo "  swagger-gen      - regenerate OpenAPI/Swagger docs (docs/)"
	@echo "  build test lint fmt tidy migrate-up migrate-down docker-up docker-down docker-build clean install-air"

feature:
	@test -n "$(name)" || (echo "Usage: make feature name=payment"; exit 1)
	@ROOT="$(CURDIR)" NAME="$(name)" ./scripts/new-feature.sh

swagger-gen:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs --parseInternal --parseDependency

install-air:
	go install github.com/air-verse/air@latest

dev:
	@command -v air >/dev/null 2>&1 || { echo "Install air: make install-air"; exit 1; }
	$(RUN_ENV) air

run: build
	$(RUN_ENV) ./bin/api

build:
	@mkdir -p bin
	go build -o bin/api ./cmd/api

test:
	go test ./... -race -count=1 -cover

lint:
	@which golangci-lint >/dev/null 2>&1 || { echo "Install golangci-lint: https://golangci-lint.run"; exit 1; }
	golangci-lint run

fmt:
	gofmt -s -w .
	go fmt ./...

tidy:
	go mod tidy

migrate-up:
	@which migrate >/dev/null 2>&1 || { echo "Install golang-migrate: https://github.com/golang-migrate/migrate"; exit 1; }
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up -d postgres redis

docker-down:
	docker compose down

docker-build:
	docker compose build api

clean:
	rm -rf bin/
