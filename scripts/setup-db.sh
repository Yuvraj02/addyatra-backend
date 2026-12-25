#!/usr/bin/env bash
# Idempotent PostgreSQL schema initialization for AddYatra modules.
# Creates required schemas and extensions. Does NOT create tables — run migrate.sh after.
#
# Usage:
#   export DATABASE_URL='postgres://addyatra:addyatra@localhost:5432/addyatra?sslmode=disable'
#   ./scripts/setup-db.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ -f "$ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/.env"
  set +a
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

need() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing dependency: $1" >&2
    exit 1
  }
}
need psql

SCHEMAS=(users auth businesses vehicles drivers routes advertisements bookings payments analytics)

echo "==> ensuring extensions and module schemas"

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 <<SQL
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

$(for schema in "${SCHEMAS[@]}"; do
  echo "CREATE SCHEMA IF NOT EXISTS ${schema};"
done)
SQL

echo "==> database schemas ready"
echo "    next: ./scripts/migrate.sh"
