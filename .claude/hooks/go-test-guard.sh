#!/bin/bash
# go-test-guard — PostToolUse hook
# Enforces two rules on every .go file edit or creation:
#   1. If a new non-test .go file was written, warn if no _test.go exists.
#   2. Run go test for the affected package and exit 1 on failure.
set -uo pipefail

# ── Extract tool name and file path from JSON input ───────────────────────────

TOOL_NAME="${CLAUDE_TOOL_NAME:-}"
FILE=$(python3 -c "
import sys, json
try:
    d = json.load(sys.stdin)
    print(d.get('file_path', ''))
except Exception:
    print('')
" <<< "${CLAUDE_TOOL_INPUT:-}")

# Only act on .go source files
if [[ "$FILE" != *.go ]] || [[ "$FILE" == *"/vendor/"* ]] || [[ "$FILE" == *.pb.go ]]; then
  exit 0
fi

PKG_DIR=$(dirname "$FILE")
BASENAME=$(basename "$FILE")
cd "$CLAUDE_PROJECT_DIR"
REL=$(python3 -c "import os; print(os.path.relpath('$PKG_DIR', '$CLAUDE_PROJECT_DIR'))" 2>/dev/null || echo ".")

# ── Rule 1: warn if a new non-test .go has no companion _test.go ───────────────

if [[ "$TOOL_NAME" == "Write" ]] && [[ "$BASENAME" != *_test.go ]]; then
  TEST_CANDIDATE="${PKG_DIR}/${BASENAME%.go}_test.go"
  if [[ ! -f "$TEST_CANDIDATE" ]]; then
    # Check if there's any _test.go in the package at all
    if ! ls "$PKG_DIR"/*_test.go 2>/dev/null | grep -q .; then
      echo "⚠️  go-test-guard: $BASENAME es nuevo y el paquete no tiene _test.go."
      echo "   Crea $BASENAME → debes crear también ${BASENAME%.go}_test.go"
      echo "   Sigue el patrón del skill go-test-guard para el tipo de archivo."
    fi
  fi
fi

# ── Rule 2: run tests for the affected package ────────────────────────────────

echo "── go-test-guard: go test ./$REL/... ──────────────────────────────────"

if go test "./$REL/..." -count=1 -timeout 60s 2>&1; then
  echo "✅ Tests passed"
else
  echo ""
  echo "❌ Tests failed — analiza el error, aplica el fix mínimo y vuelve a editar."
  exit 1
fi
