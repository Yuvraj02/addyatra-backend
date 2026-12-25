#!/usr/bin/env bash
# Validate Atlas checksum integrity for every module-owned migration directory.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

need() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing dependency: $1" >&2
    exit 1
  }
}
need atlas

MODULES=(users auth businesses vehicles drivers routes advertisements bookings payments analytics)

for module in "${MODULES[@]}"; do
  dir="internal/modules/${module}/migrations"
  echo "==> validate ${module} (${dir})"
  atlas migrate validate --dir "file://${dir}"
done

echo "==> all migration directories valid"
