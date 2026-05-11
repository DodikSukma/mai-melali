# ============================================================
#  MaiMelali — Root Makefile
#  Manages Auth · Point · Business · Visit services + Frontend
#  Compatible with macOS (Apple Silicon)
# ============================================================

SHELL := /bin/bash
.PHONY: dev stop restart health logs migrate test build clean \
        _check-deps _setup-dirs

# ── Absolute paths ───────────────────────────────────────────
ROOT         := $(shell pwd)
LOG_DIR      := $(ROOT)/logs
PID_DIR      := $(ROOT)/pids
SCRIPTS_DIR  := $(ROOT)/scripts

AUTH_DIR     := $(ROOT)/backend/auth-service
POINT_DIR    := $(ROOT)/backend/point-service
BUSINESS_DIR := $(ROOT)/backend/business-service
VISIT_DIR    := $(ROOT)/backend/visit-service
FRONTEND_DIR := $(ROOT)/frontend

# ── ANSI color codes (interpreted by printf) ─────────────────
RED     := \033[0;31m
GREEN   := \033[0;32m
YELLOW  := \033[1;33m
BLUE    := \033[0;34m
CYAN    := \033[0;36m
MAGENTA := \033[0;35m
BOLD    := \033[1m
NC      := \033[0m

# ============================================================
#  dev — Start all services in background, save PIDs, show table
# ============================================================
dev: _check-deps _setup-dirs
	@printf "$(BOLD)Starting MaiMelali services...$(NC)\n\n"
	@bash "$(SCRIPTS_DIR)/start-service.sh" \
		"Auth Service"     "$(AUTH_DIR)"     "go run ./cmd/main.go" \
		"$(LOG_DIR)/auth.log"     "$(PID_DIR)/auth.pid"
	@bash "$(SCRIPTS_DIR)/start-service.sh" \
		"Point Service"    "$(POINT_DIR)"    "go run ./cmd/main.go" \
		"$(LOG_DIR)/point.log"    "$(PID_DIR)/point.pid"
	@bash "$(SCRIPTS_DIR)/start-service.sh" \
		"Business Service" "$(BUSINESS_DIR)" "go run ./cmd/main.go" \
		"$(LOG_DIR)/business.log" "$(PID_DIR)/business.pid"
	@bash "$(SCRIPTS_DIR)/start-service.sh" \
		"Visit Service"    "$(VISIT_DIR)"    "go run ./cmd/main.go" \
		"$(LOG_DIR)/visit.log"    "$(PID_DIR)/visit.pid"
	@bash "$(SCRIPTS_DIR)/start-service.sh" \
		"Frontend"         "$(FRONTEND_DIR)" "npm run dev" \
		"$(LOG_DIR)/frontend.log" "$(PID_DIR)/frontend.pid"
	@printf "\n"
	@printf "╔══════════════════════════════════════╗\n"
	@printf "║         MaiMelali Services           ║\n"
	@printf "╠══════════════════════════════════════╣\n"
	@printf "║  Auth Service     → localhost:8001   ║\n"
	@printf "║  Point Service    → localhost:8002   ║\n"
	@printf "║  Business Service → localhost:8003   ║\n"
	@printf "║  Visit Service    → localhost:8004   ║\n"
	@printf "║  Frontend         → localhost:3000   ║\n"
	@printf "╚══════════════════════════════════════╝\n"
	@printf "\n"
	@printf "Use '$(CYAN)make stop$(NC)'   to stop all services\n"
	@printf "Use '$(CYAN)make logs$(NC)'   to view logs\n"
	@printf "Use '$(CYAN)make health$(NC)' to check status\n\n"

# ============================================================
#  stop — Send SIGTERM; escalate to SIGKILL after 5 s
# ============================================================
stop:
	@printf "$(BOLD)Stopping all MaiMelali services...$(NC)\n\n"
	@_stop() { \
		local name="$$1" pid_file="$$2"; \
		if [ ! -f "$$pid_file" ]; then \
			printf "  $(YELLOW)%-18s$(NC)  no PID file\n" "$$name"; \
			return; \
		fi; \
		local pid; \
		pid=$$(cat "$$pid_file"); \
		if ! kill -0 "$$pid" 2>/dev/null; then \
			printf "  $(YELLOW)%-18s$(NC)  already stopped\n" "$$name"; \
			rm -f "$$pid_file"; \
			return; \
		fi; \
		kill -TERM "$$pid" 2>/dev/null; \
		local waited=0; \
		while kill -0 "$$pid" 2>/dev/null && [ $$waited -lt 10 ]; do \
			sleep 0.5; \
			waited=$$((waited + 1)); \
		done; \
		if kill -0 "$$pid" 2>/dev/null; then \
			kill -KILL "$$pid" 2>/dev/null; \
			printf "  $(RED)✗$(NC) %-18s force-killed (SIGKILL)\n" "$$name"; \
		else \
			printf "  $(GREEN)✓$(NC) %-18s stopped\n" "$$name"; \
		fi; \
		rm -f "$$pid_file"; \
	}; \
	_stop "Auth Service"     "$(PID_DIR)/auth.pid"; \
	_stop "Point Service"    "$(PID_DIR)/point.pid"; \
	_stop "Business Service" "$(PID_DIR)/business.pid"; \
	_stop "Visit Service"    "$(PID_DIR)/visit.pid"; \
	_stop "Frontend"         "$(PID_DIR)/frontend.pid"; \
	printf "\n$(GREEN)All services stopped.$(NC)\n"

# ============================================================
#  restart — Stop then start
# ============================================================
restart: stop dev

# ============================================================
#  health — Hit /health on every service and print status table
# ============================================================
health:
	@printf "$(BOLD)Checking MaiMelali service health...$(NC)\n\n"
	@_check() { \
		local name="$$1" port="$$2" path="$$3"; \
		local code; \
		code=$$(curl -s -o /dev/null -w "%{http_code}" \
			--connect-timeout 2 --max-time 3 \
			"http://localhost:$$port$$path" 2>/dev/null); \
		if [ "$$code" = "200" ]; then \
			printf "  $(GREEN)✓ OK$(NC)   %-18s :%-6s\n" "$$name" "$$port"; \
		else \
			printf "  $(RED)✗ DOWN$(NC) %-18s :%-6s  (HTTP $$code)\n" "$$name" "$$port"; \
		fi; \
	}; \
	_check "Auth Service"     8001 "/api/v1/health"; \
	_check "Point Service"    8002 "/api/v1/health"; \
	_check "Business Service" 8003 "/api/v1/health"; \
	_check "Visit Service"    8004 "/api/v1/health"; \
	_check "Frontend"         3000 "/"; \
	printf "\n"

# ============================================================
#  logs — Tail all log files with distinct colored prefixes
#         Press Ctrl+C to exit; all tail processes stop cleanly
# ============================================================
logs:
	@if ! ls "$(LOG_DIR)"/*.log > /dev/null 2>&1; then \
		printf "$(YELLOW)No log files found. Run 'make dev' first.$(NC)\n"; \
		exit 1; \
	fi
	@printf "$(BOLD)Tailing all service logs$(NC) $(CYAN)(Ctrl+C to stop)$(NC)\n\n"
	@trap 'kill 0' INT TERM EXIT; \
	tail -n 20 -f "$(LOG_DIR)/auth.log"     2>/dev/null \
		| awk 'BEGIN{p="\033[0;36m[AUTH]    \033[0m"} {print p " " $$0; fflush()}' & \
	tail -n 20 -f "$(LOG_DIR)/point.log"    2>/dev/null \
		| awk 'BEGIN{p="\033[1;33m[POINT]   \033[0m"} {print p " " $$0; fflush()}' & \
	tail -n 20 -f "$(LOG_DIR)/business.log" 2>/dev/null \
		| awk 'BEGIN{p="\033[0;32m[BUSINESS]\033[0m"} {print p " " $$0; fflush()}' & \
	tail -n 20 -f "$(LOG_DIR)/visit.log"    2>/dev/null \
		| awk 'BEGIN{p="\033[0;34m[VISIT]   \033[0m"} {print p " " $$0; fflush()}' & \
	tail -n 20 -f "$(LOG_DIR)/frontend.log" 2>/dev/null \
		| awk 'BEGIN{p="\033[0;35m[FRONTEND]\033[0m"} {print p " " $$0; fflush()}' & \
	wait

# ============================================================
#  migrate — Run DB migrations for every backend service
# ============================================================
migrate:
	@printf "$(BOLD)Running database migrations...$(NC)\n\n"
	@_migrate() { \
		local name="$$1" dir="$$2"; \
		printf "$(CYAN)▶  $$name$(NC)\n"; \
		if $(MAKE) -C "$$dir" migrate 2>&1; then \
			printf "$(GREEN)   ✓ $$name migration OK$(NC)\n\n"; \
		else \
			printf "$(RED)   ✗ $$name migration FAILED$(NC)\n\n"; \
		fi; \
	}; \
	_migrate "Auth Service"     "$(AUTH_DIR)"; \
	_migrate "Point Service"    "$(POINT_DIR)"; \
	_migrate "Business Service" "$(BUSINESS_DIR)"; \
	_migrate "Visit Service"    "$(VISIT_DIR)"; \
	printf "$(GREEN)$(BOLD)All migrations complete.$(NC)\n"

# ============================================================
#  test — Run tests for every backend service; print aggregate
# ============================================================
test:
	@printf "$(BOLD)Running all tests...$(NC)\n\n"
	@total_pass=0; total_fail=0; \
	_run_test() { \
		local name="$$1" dir="$$2" tmpfile; \
		tmpfile=$$(mktemp); \
		printf "$(CYAN)▶  $$name$(NC)\n"; \
		$(MAKE) -C "$$dir" test 2>&1 | tee "$$tmpfile"; \
		local make_rc="$${PIPESTATUS[0]}"; \
		local pass fail; \
		pass=$$(grep -c "^--- PASS" "$$tmpfile" 2>/dev/null || true); \
		fail=$$(grep -c "^--- FAIL" "$$tmpfile" 2>/dev/null || true); \
		[ -z "$$pass" ] && pass=0; \
		[ -z "$$fail" ] && fail=0; \
		total_pass=$$((total_pass + pass)); \
		total_fail=$$((total_fail + fail)); \
		if [ "$$make_rc" -eq 0 ]; then \
			printf "$(GREEN)   ✓ $$name: $$pass passed$(NC)\n\n"; \
		else \
			printf "$(RED)   ✗ $$name: $$pass passed, $$fail failed$(NC)\n\n"; \
		fi; \
		rm -f "$$tmpfile"; \
	}; \
	_run_test "Auth Service"     "$(AUTH_DIR)"; \
	_run_test "Point Service"    "$(POINT_DIR)"; \
	_run_test "Business Service" "$(BUSINESS_DIR)"; \
	_run_test "Visit Service"    "$(VISIT_DIR)"; \
	printf "$(BOLD)─────────────────────────────────────$(NC)\n"; \
	printf "$(BOLD)Test Summary$(NC)\n"; \
	printf "  Total PASS: $(GREEN)$$total_pass$(NC)\n"; \
	if [ $$total_fail -gt 0 ]; then \
		printf "  Total FAIL: $(RED)$$total_fail$(NC)\n\n"; \
		exit 1; \
	else \
		printf "  Total FAIL: $(GREEN)0$(NC)\n\n"; \
	fi

# ============================================================
#  build — Compile all Go binaries and the Next.js bundle
# ============================================================
build:
	@printf "$(BOLD)Building all services...$(NC)\n\n"
	@for entry in \
		"Auth Service:$(AUTH_DIR)" \
		"Point Service:$(POINT_DIR)" \
		"Business Service:$(BUSINESS_DIR)" \
		"Visit Service:$(VISIT_DIR)"; \
	do \
		name="$${entry%%:*}"; dir="$${entry##*:}"; \
		printf "$(CYAN)▶  $$name$(NC)\n"; \
		if $(MAKE) -C "$$dir" build 2>&1; then \
			printf "$(GREEN)   ✓ $$name built$(NC)\n\n"; \
		else \
			printf "$(RED)   ✗ $$name build FAILED$(NC)\n\n"; \
			exit 1; \
		fi; \
	done
	@printf "$(CYAN)▶  Frontend$(NC)\n"
	@if cd "$(FRONTEND_DIR)" && npm run build 2>&1; then \
		printf "$(GREEN)   ✓ Frontend built$(NC)\n\n"; \
	else \
		printf "$(RED)   ✗ Frontend build FAILED$(NC)\n\n"; \
		exit 1; \
	fi
	@printf "$(GREEN)$(BOLD)Build complete.$(NC)\n"

# ============================================================
#  clean — Remove build artifacts, logs, and PID files
# ============================================================
clean:
	@printf "$(BOLD)Cleaning build artifacts...$(NC)\n\n"
	@for dir in \
		"$(AUTH_DIR)" \
		"$(POINT_DIR)" \
		"$(BUSINESS_DIR)" \
		"$(VISIT_DIR)"; \
	do \
		rm -rf "$$dir/build"; \
		printf "  Removed $$dir/build\n"; \
	done
	@rm -rf "$(FRONTEND_DIR)/.next"
	@printf "  Removed frontend/.next\n"
	@rm -rf "$(LOG_DIR)" "$(PID_DIR)"
	@printf "  Removed logs/ and pids/\n"
	@printf "\n$(GREEN)Clean complete.$(NC)\n"

# ============================================================
#  Internal helpers
# ============================================================
_check-deps:
	@bash "$(SCRIPTS_DIR)/check-deps.sh" "$(ROOT)"

_setup-dirs:
	@mkdir -p "$(LOG_DIR)" "$(PID_DIR)"
	@touch \
		"$(LOG_DIR)/auth.log" \
		"$(LOG_DIR)/point.log" \
		"$(LOG_DIR)/business.log" \
		"$(LOG_DIR)/visit.log" \
		"$(LOG_DIR)/frontend.log"
