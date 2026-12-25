#!/usr/bin/env bash
# Apply Atlas migrations for every module in dependency order.
# Each module owns internal/modules/{module}/migrations and its revision schema.
#
# Usage:
#   ./scripts/migrate.sh              # all modules
#   ./scripts/migrate.sh users        # one module
#   ./scripts/migrate.sh --status     # status for all
#   ./scripts/migrate.sh --dry-run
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
need atlas

# Deterministic dependency order. Paths resolve under internal/modules/<name>/migrations.
MODULES=(users auth businesses vehicles drivers routes advertisements bookings payments analytics)

module_dir() {
  printf 'internal/modules/%s/migrations' "$1"
}

# Neon and some proxies ignore SET search_path. Pass it as a startup option so
# Atlas reads/writes <module>.atlas_schema_revisions instead of public.
atlas_url() {
  local module="$1"
  local url="$DATABASE_URL"
  local opt="options=-csearch_path%3D${module}"
  if [[ "$url" == *"?"* ]]; then
    printf '%s&%s' "$url" "$opt"
  else
    printf '%s?%s' "$url" "$opt"
  fi
}

MODE="apply"
DRY_RUN=0
FILTER=""

for arg in "$@"; do
  case "$arg" in
    --status) MODE="status" ;;
    --dry-run) DRY_RUN=1 ;;
    -h|--help)
      sed -n '2,12p' "$0"
      exit 0
      ;;
    *)
      FILTER="$arg"
      ;;
  esac
done

if [[ -n "$FILTER" ]]; then
  MODULES=("$FILTER")
fi

for module in "${MODULES[@]}"; do
  dir="$(module_dir "$module")"
  if [[ ! -d "$dir" ]]; then
    echo "missing migration directory: $dir" >&2
    exit 1
  fi
  if [[ ! -f "$dir/atlas.sum" ]]; then
    echo "missing atlas.sum for ${module}; run: make migrate-hash" >&2
    exit 1
  fi

  echo "==> ${MODE}: module ${module} (${dir})"
  case "$MODE" in
    status)
      # --allow-dirty: schemas are created by setup-db.sh before any module apply.
      atlas migrate status \
        --dir "file://${dir}" \
        --url "$(atlas_url "$module")" \
        --revisions-schema "$module" \
        --allow-dirty
      ;;
    apply)
      # --allow-dirty: setup-db.sh creates all module schemas first. Atlas would
      # otherwise treat those empty schemas as unrelated dirty state when applying
      # the first module directory. Revision history remains isolated per module
      # via --revisions-schema.
      args=(
        migrate apply
        --dir "file://${dir}"
        --url "$(atlas_url "$module")"
        --revisions-schema "$module"
        --allow-dirty
      )
      if [[ "$DRY_RUN" == "1" ]]; then
        args+=(--dry-run)
      fi
      atlas "${args[@]}"
      ;;
    *)
      echo "unknown mode: ${MODE}" >&2
      exit 1
      ;;
  esac
done

echo "==> ${MODE} complete"
