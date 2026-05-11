#!/usr/bin/env bash
# check-deps.sh — Verify all MaiMelali dependencies are available
#
# Usage (called by Makefile):
#   ./scripts/check-deps.sh <root-dir>
#
# Exit codes:
#   0  All required dependencies present (warnings may still print)
#   1  A required dependency is missing

set -uo pipefail

ROOT="${1:?check-deps.sh: missing argument: root-dir}"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BOLD='\033[1m'
NC='\033[0m'

warnings=0
errors=0

_ok()   { printf "  ${GREEN}✓${NC}  %s\n" "$1"; }
_warn() { printf "  ${YELLOW}⚠${NC}  %s\n" "$1"; warnings=$((warnings + 1)); }
_fail() { printf "  ${RED}✗${NC}  %s\n" "$1"; errors=$((errors + 1)); }

printf "${BOLD}Checking dependencies...${NC}\n\n"

# ── Required: Go ─────────────────────────────────────────────
if command -v go &>/dev/null; then
  go_ver=$(go version | awk '{print $3}')
  _ok "Go           $go_ver"
else
  _fail "Go           not found — install from https://go.dev/dl/"
fi

# ── Required: Node.js ────────────────────────────────────────
if command -v node &>/dev/null; then
  node_ver=$(node --version)
  _ok "Node.js      $node_ver"
else
  _fail "Node.js      not found — install from https://nodejs.org/"
fi

# ── Required: npm ────────────────────────────────────────────
if command -v npm &>/dev/null; then
  npm_ver=$(npm --version)
  _ok "npm          v$npm_ver"
else
  _fail "npm          not found (should ship with Node.js)"
fi

# ── Required: curl (used by make health) ─────────────────────
if command -v curl &>/dev/null; then
  curl_ver=$(curl --version | head -1 | awk '{print $2}')
  _ok "curl         v$curl_ver"
else
  _fail "curl         not found — install via 'brew install curl'"
fi

# ── Recommended: PostgreSQL ───────────────────────────────────
if command -v pg_isready &>/dev/null; then
  if pg_isready -q 2>/dev/null; then
    _ok "PostgreSQL   running"
  else
    _warn "PostgreSQL   pg_isready reports not ready (services may fail to start)"
  fi
elif command -v psql &>/dev/null; then
  if psql -c '\q' 2>/dev/null; then
    _ok "PostgreSQL   running"
  else
    _warn "PostgreSQL   psql found but connection failed (services may fail to start)"
  fi
else
  _warn "PostgreSQL   pg_isready/psql not in PATH — cannot verify DB status"
fi

# ── .env files ───────────────────────────────────────────────
printf "\n${BOLD}Checking .env files...${NC}\n\n"

services=(
  "auth-service:backend/auth-service/.env"
  "point-service:backend/point-service/.env"
  "business-service:backend/business-service/.env"
  "visit-service:backend/visit-service/.env"
)

for entry in "${services[@]}"; do
  svc="${entry%%:*}"
  env_path="${ROOT}/${entry##*:}"
  if [ -f "$env_path" ]; then
    _ok "$svc  .env found"
  else
    _warn "$svc  .env missing — copy .env.example and fill in values"
  fi
done

# ── Summary ───────────────────────────────────────────────────
printf "\n"

if [ "$errors" -gt 0 ]; then
  printf "${RED}${BOLD}✗ $errors required dependency/dependencies missing.${NC}\n"
  printf "  Fix the issues above, then run 'make dev' again.\n\n"
  exit 1
fi

if [ "$warnings" -gt 0 ]; then
  printf "${YELLOW}⚠  $warnings warning(s) — services may not start correctly.${NC}\n\n"
else
  printf "${GREEN}All dependencies OK.${NC}\n\n"
fi

exit 0
