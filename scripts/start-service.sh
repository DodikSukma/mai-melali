#!/usr/bin/env bash
# start-service.sh — Start one MaiMelali service in the background
#
# Usage:
#   ./scripts/start-service.sh <name> <dir> <cmd> <log-file> <pid-file>
#
# Arguments:
#   name     Human-readable service name (for log output)
#   dir      Absolute path to the service directory
#   cmd      Shell command to run (e.g. "go run ./cmd/main.go")
#   log-file Absolute path to the log file
#   pid-file Absolute path where the PID will be saved

set -uo pipefail

NAME="${1:?start-service.sh: missing argument: name}"
DIR="${2:?start-service.sh: missing argument: dir}"
CMD="${3:?start-service.sh: missing argument: cmd}"
LOG_FILE="${4:?start-service.sh: missing argument: log-file}"
PID_FILE="${5:?start-service.sh: missing argument: pid-file}"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

# ── Guard: already running ────────────────────────────────────
if [ -f "$PID_FILE" ]; then
  existing_pid=$(cat "$PID_FILE")
  if kill -0 "$existing_pid" 2>/dev/null; then
    printf "  ${YELLOW}↻${NC} %-18s already running (PID: %s)\n" "$NAME" "$existing_pid"
    exit 0
  fi
  # Stale PID file — remove it
  rm -f "$PID_FILE"
fi

# ── Guard: directory must exist ───────────────────────────────
if [ ! -d "$DIR" ]; then
  printf "  ${RED}✗${NC} %-18s directory not found: %s\n" "$NAME" "$DIR"
  exit 1
fi

# ── Start the service ─────────────────────────────────────────
# exec inside the subshell replaces it with the actual process,
# so $! is the PID of the real service process (not a wrapper shell).
(cd "$DIR" && eval "exec $CMD") >> "$LOG_FILE" 2>&1 &
PID=$!

# Give the process a moment — if it dies within 0.8 s it clearly failed.
sleep 0.8
if ! kill -0 "$PID" 2>/dev/null; then
  printf "  ${RED}✗${NC} %-18s failed to start — check %s\n" "$NAME" "$LOG_FILE"
  exit 1
fi

echo "$PID" > "$PID_FILE"
printf "  ${GREEN}✓${NC} %-18s started  (PID: %-6s) log → %s\n" \
  "$NAME" "$PID" "$LOG_FILE"
