# MaiMelali — Business Service Makefile

BINARY    := business-service
BUILD_DIR := ./build
MAIN      := ./cmd/main.go
MIGRATIONS := ./migrations

GREEN  := \033[0;32m
YELLOW := \033[1;33m
RESET  := \033[0m

.PHONY: all run build test test-cover test-repo migrate lint tidy clean help

## help: Show this help message
help:
	@grep -E '^## ' Makefile | sed 's/## /  /'

## run: Run the service on port 8003 (requires .env)
run:
	@echo "$(GREEN)Starting Business Service on :8003…$(RESET)"
	go run $(MAIN)

## build: Compile to ./build/business-service
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) $(MAIN)
	@echo "$(GREEN)Binary: $(BUILD_DIR)/$(BINARY)$(RESET)"

## test: Run all unit tests (no DB required)
test:
	@echo "$(GREEN)Running unit tests…$(RESET)"
	go test ./tests/... -v -count=1

## test-cover: Run tests with HTML coverage report
test-cover:
	go test ./... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report: coverage.html$(RESET)"

## test-repo: Run repository integration tests (requires TEST_DB_DSN)
test-repo:
	@echo "$(YELLOW)Running repository integration tests…$(RESET)"
	TEST_DB_DSN="$$(grep -v '^#' .env 2>/dev/null | grep DB_HOST | head -1)" \
	  go test ./tests/... -v -run TestBizRepo -count=1

## migrate: Apply all SQL migrations to the database
migrate:
	@echo "$(GREEN)Applying migrations…$(RESET)"
	@export $$(grep -v '^#' .env 2>/dev/null | grep -v '^$$' | xargs) && \
	  for f in $(MIGRATIONS)/*.sql; do \
	    echo "  → $$f"; \
	    PGPASSWORD=$$DB_PASSWORD psql \
	      -h $$DB_HOST -p $$DB_PORT -U $$DB_USER -d $$DB_NAME -f "$$f"; \
	  done
	@echo "$(GREEN)Migrations complete.$(RESET)"

## lint: Run golangci-lint or fall back to go vet
lint:
	@if command -v golangci-lint &> /dev/null; then \
	  golangci-lint run ./...; \
	else \
	  echo "$(YELLOW)golangci-lint not installed — running go vet$(RESET)"; \
	  go vet ./...; \
	fi

## tidy: Tidy and verify go modules
tidy:
	go mod tidy && go mod verify
	@echo "$(GREEN)Done.$(RESET)"

## clean: Remove build artefacts
clean:
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	@echo "$(GREEN)Clean.$(RESET)"
