## MaiMelali Auth Service — Makefile
## Run any target with: make <target>

# Binary name and output directory
BINARY    := maimelali-auth
BUILD_DIR := ./bin

# Go build flags
LDFLAGS := -ldflags="-s -w"

# Default target
.DEFAULT_GOAL := help

.PHONY: help run build test test-cover migrate lint tidy clean docker-up docker-down

## help: Show this help message
help:
	@echo "MaiMelali Auth Service"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@grep -E '^## [a-z]' Makefile | sed 's/## /  /'

## run: Run the service in development mode (requires .env or env vars set)
run:
	go run ./cmd/main.go

## build: Compile the service binary to ./bin/maimelali-auth
build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./cmd/main.go
	@echo "✓ Built: $(BUILD_DIR)/$(BINARY)"

## test: Run all unit tests (no DB required)
test:
	go test ./... -v -count=1 -timeout 60s

## test-cover: Run tests with coverage report
test-cover:
	go test ./... -coverprofile=coverage.out -covermode=atomic -timeout 60s
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

## test-integration: Run repository integration tests (requires TEST_DB_DSN)
test-integration:
	TEST_DB_DSN="$(TEST_DB_DSN)" go test ./tests/ -v -run TestRepository -timeout 60s

## migrate: Run all SQL migrations against the DB (requires migrate CLI)
## Install: brew install golang-migrate  or  go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate:
	migrate -path ./migrations -database "$(DB_URL)" up
	@echo "✓ Migrations applied"

## migrate-down: Roll back the last migration
migrate-down:
	migrate -path ./migrations -database "$(DB_URL)" down 1

## migrate-status: Show migration status
migrate-status:
	migrate -path ./migrations -database "$(DB_URL)" version

## lint: Run golangci-lint (install: brew install golangci-lint)
lint:
	golangci-lint run ./... --timeout 5m

## tidy: Tidy and verify go.mod and go.sum
tidy:
	go mod tidy
	go mod verify
	@echo "✓ go.mod and go.sum are tidy"

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html

## docker-up: Start PostgreSQL container for local development
docker-up:
	docker-compose -f ../docker-compose.yml up -d
	@echo "✓ PostgreSQL running on localhost:5432"

## docker-down: Stop and remove the PostgreSQL container
docker-down:
	docker-compose -f ../docker-compose.yml down

## docker-logs: Follow PostgreSQL container logs
docker-logs:
	docker-compose -f ../docker-compose.yml logs -f postgres
