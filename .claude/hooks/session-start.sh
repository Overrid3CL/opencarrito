#!/bin/bash
# Session startup hook — only runs in remote Claude Code environments.
# Starts the local PostgreSQL 16 cluster and ensures the test database
# exists so that DB-dependent go tests can run without any manual setup.
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

# ── PostgreSQL ────────────────────────────────────────────────────────────────

PG_VERSION=16
PG_CLUSTER=main
PG_TEST_DB=opencarrito_test
PG_USER=postgres
PG_PASSWORD=toor

# Start cluster if not already running
if ! pg_isready -h 127.0.0.1 -p 5432 -q 2>/dev/null; then
  pg_ctlcluster "$PG_VERSION" "$PG_CLUSTER" start
  # Wait until accepting connections (max 15 s)
  for i in $(seq 1 15); do
    pg_isready -h 127.0.0.1 -p 5432 -q && break
    sleep 1
  done
fi

# Ensure the postgres role has the expected password
sudo -u postgres psql -q -c "ALTER USER $PG_USER WITH PASSWORD '$PG_PASSWORD';" 2>/dev/null || true

# Create test database if it doesn't exist
sudo -u postgres psql -q -tc "SELECT 1 FROM pg_database WHERE datname='$PG_TEST_DB'" \
  | grep -q 1 \
  || sudo -u postgres psql -q -c "CREATE DATABASE $PG_TEST_DB OWNER $PG_USER;"

# ── Expose test DB env vars to all Claude tools in this session ───────────────

if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  cat >> "$CLAUDE_ENV_FILE" <<ENV
export DB_HOST=127.0.0.1
export DB_PORT=5432
export DB_DATABASE=$PG_TEST_DB
export DB_USERNAME=$PG_USER
export DB_PASSWORD=$PG_PASSWORD
ENV
fi

echo "PostgreSQL ready — test DB: $PG_TEST_DB"

# ── golangci-lint v1.64.8 (same version as CI) ───────────────────────────────

LINT_BIN="$(go env GOPATH)/bin/golangci-lint"
if ! "$LINT_BIN" version 2>/dev/null | grep -q "1\.64\."; then
  # go1.24.7 is installed locally and GOTOOLCHAIN=auto selects it for golangci-lint
  # (its go.mod requires go 1.24). Force go1.25.0 so the binary can analyze this
  # project's Go 1.25 code without the "language version too low" error.
  GOTOOLCHAIN=go1.25.0 go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
fi

echo "golangci-lint ready — $("$LINT_BIN" version 2>&1 | head -1)"
