#!/usr/bin/env bash
# Idempotent demo seed. Refuses production unless SEED_FORCE=1.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ -f "$ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/.env"
  set +a
fi

export GOROOT="${GOROOT:-/home/yuvraj/go}"
export GOPATH="${GOPATH:-/home/yuvraj/gopkg}"
export PATH="${GOROOT}/bin:${PATH}"

go run ./cmd/seed
