# MaiMelali — Point Service Makefile
# Usage: make <target>

BINARY     := point-service
BUILD_DIR  := ./build
MAIN       := ./cmd/main.go
MIGRATIONS := ./migrations
DB_DSN     ?= $(shell grep -v '^#' .env 2>/dev/null | grep DB_ | xargs | sed 's/ /\&/g')

# Colour output
GREEN  := \033[0;32m
YELLOW := \033[1;33m
RESET  := \033[0m

.PHONY: all run build test test-cover migrate lint tidy clean help

## help: Show this help message
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Available targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /'

## run: Run the service (port 8002, requires .env)
run:
	@echo "$(GREEN)Starting Point Service on :8002…$(RESET)"
	go run $(MAIN)

## build: Compile to ./build/point-service
build:
	@mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)Building binary…$(RESET)"
	go build -o $(BUILD_DIR)/$(BINARY) $(MAIN)
	@echo "$(GREEN)Binary ready: $(BUILD_DIR)/$(BINARY)$(RESET)"

## test: Run all unit tests (no DB required)
test:
	@echo "$(GREEN)Running unit tests…$(RESET)"
	go test ./tests/... -v -count=1 -run 'Test[^R][^e][^p]'

## test-cover: Run tests with HTML coverage report
test-cover:
	@echo "$(GREEN)Running tests with coverage…$(RESET)"
	go test ./... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report: coverage.html$(RESET)"

## test-repo: Run repository integration tests (requires TEST_DB_DSN)
test-repo:
	@echo "$(YELLOW)Running repository integration tests (requires TEST_DB_DSN)…$(RESET)"
	TEST_DB_DSN="$$(grep -v '^#' .env | grep -E '^DB_' | awk -F= '{print $$2}' | tr '\n' ' ')" \
	  go test ./tests/... -v -run TestRepository -count=1

## migrate: Apply all SQL migrations to the database
migrate:
	@echo "$(GREEN)Applying migrations…$(RESET)"
	@if ! command -v psql &> /dev/null; then \
	  echo "$(YELLOW)psql not found — install PostgreSQL client tools$(RESET)"; exit 1; \
	fi
	@export $$(grep -v '^#' .env | xargs) && \
	  for f in $(MIGRATIONS)/*.sql; do \
	    echo "  → $$f"; \
	    PGPASSWORD=$$DB_PASSWORD psql \
	      -h $$DB_HOST -p $$DB_PORT -U $$DB_USER -d $$DB_NAME -f "$$f"; \
	  done
	@echo "$(GREEN)Migrations complete.$(RESET)"

## lint: Run golangci-lint (install separately: https://golangci-lint.run)
lint:
	@if command -v golangci-lint &> /dev/null; then \
	  echo "$(GREEN)Running golangci-lint…$(RESET)"; \
	  golangci-lint run ./...; \
	else \
	  echo "$(YELLOW)golangci-lint not installed — running go vet instead$(RESET)"; \
	  go vet ./...; \
	fi

## tidy: Tidy and verify go modules
tidy:
	@echo "$(GREEN)Running go mod tidy…$(RESET)"
	go mod tidy
	go mod verify
	@echo "$(GREEN)Done.$(RESET)"

## clean: Remove build artefacts
clean:
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	@echo "$(GREEN)Clean.$(RESET)"
