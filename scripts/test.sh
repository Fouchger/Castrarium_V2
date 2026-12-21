#!/usr/bin/env bash
# Runs every check CI runs, locally, in throwaway containers - so nothing
# needs Go or Node installed on the host. Run this before opening a PR.
#
#   ./scripts/test.sh            # everything
#   ./scripts/test.sh go         # backend only (build, vet, lint, vuln, tests)
#   ./scripts/test.sh web        # frontend only (lint, tests, build, audit)
#
# The Go integration tests use a disposable Postgres container; Redis is
# in-process (miniredis).
set -euo pipefail
cd "$(dirname "$0")/.."

GO_IMAGE="golang:1.27"
NODE_IMAGE="node:24-alpine"
LINT_IMAGE="golangci/golangci-lint:latest"
what="${1:-all}"
# Stop Git Bash from rewriting container paths.
export MSYS_NO_PATHCONV=1
ROOT="$(pwd -W 2>/dev/null || pwd)"

run_go() {
  local net="castrarium-test-$$" pg="castrarium-test-pg-$$"
  docker network create "$net" >/dev/null
  trap 'docker rm -f "$pg" >/dev/null 2>&1; docker network rm "$net" >/dev/null 2>&1' RETURN
  docker run -d --name "$pg" --network "$net" -e POSTGRES_PASSWORD=pw postgres:18 >/dev/null
  until docker exec "$pg" pg_isready -U postgres >/dev/null 2>&1; do sleep 1; done
  sleep 2

  echo "== go build / vet / test (with Postgres) =="
  docker run --rm --network "$net" -v "$ROOT:/src" -w /src \
    -e CASTRARIUM_TEST_DATABASE_URL="postgres://postgres:pw@$pg:5432/postgres?sslmode=disable" \
    "$GO_IMAGE" sh -c 'go build ./... && go vet ./... && go test -count=1 -race ./...'

  echo "== golangci-lint =="
  docker run --rm -v "$ROOT:/src" -w /src "$LINT_IMAGE" golangci-lint run ./...

  echo "== govulncheck =="
  docker run --rm -v "$ROOT:/src" -w /src "$GO_IMAGE" sh -c \
    'go install golang.org/x/vuln/cmd/govulncheck@latest >/dev/null && /go/bin/govulncheck ./...'
}

run_web() {
  echo "== web: lint / test / build / audit =="
  docker run --rm -v "$ROOT/web:/w" -w /w "$NODE_IMAGE" sh -c \
    'npm ci --no-audit --no-fund >/dev/null && npm run lint && npm test && npm run build && npm audit --omit=dev'
}

case "$what" in
  go) run_go ;;
  web) run_web ;;
  all) run_go; run_web ;;
  *) echo "usage: $0 [all|go|web]" >&2; exit 2 ;;
esac
echo "All checks passed."
