# AddYatra Backend

Modular Go monolith with PostgreSQL schemas per module and Atlas migrations.

## Stack

- Go 1.25+
- PostgreSQL
- GORM (persistence only — never AutoMigrate)
- Atlas (schema migrations)
- `net/http` ServeMux (`/v1/...`)
- `slog` structured logging

## Layout

```text
backend/
├── cmd/server/                 # composition root
├── config/                     # env + external connections
│   ├── config.go
│   ├── env.go
│   ├── db/                     # Postgres lifecycle (NewPostgres)
│   ├── redis/                  # reserved (no client yet)
│   ├── kafka/                  # reserved (no client yet)
│   └── storage/                # reserved (no client yet)
├── internal/
│   ├── modules/{name}/
│   │   ├── model/
│   │   ├── repository/
│   │   ├── service/            # one file per feature
│   │   ├── handler/
│   │   ├── helpers/            # module-local reusable support
│   │   ├── migrations/         # module-owned Atlas history
│   │   └── routes.go
│   ├── utilities/              # cross-module shared helpers
│   └── transport/http/
├── pkg/                        # stable shared packages (errorsx, logger)
└── scripts/
```

## Module layout

Each module owns model / repository / service / handler / helpers / migrations / routes.

Service operations are one file per feature (ContextJet convention), e.g. `service/create_booking.go`.

Migrations live at `internal/modules/{module}/migrations/` with an isolated `atlas.sum` and revision table in that module's PostgreSQL schema.

### Relocating migrations (already applied)

Migrations were moved from `backend/migrations/{module}/` to
`internal/modules/{module}/migrations/` without rewriting SQL files.

Atlas checksums hash file **contents**, not directory paths, so existing
`atlas.sum` files remain valid after a pure move. If SQL contents change,
re-run `make migrate-hash` and commit the updated `atlas.sum`.

Do **not** reset revision tables or re-baseline an already-migrated database
after path relocation.

## Local setup

```bash
cp .env.example .env
docker compose up -d
make db-setup
make migrate
make run
```

## Make targets

| Target | Purpose |
| --- | --- |
| `make db-setup` | Create module schemas (idempotent) |
| `make migrate` | Apply all module migrations |
| `make migrate-status` | Show per-module migration status |
| `make migrate-hash` | Recompute module `atlas.sum` files |
| `make migrate-validate` | Validate migration checksums |
| `make test` | Run Go tests |
| `make run` | Build and start the API |

## Auth roles

`CUSTOMER`, `OWNER`, `DRIVER` — enforced by backend middleware. Frontend route guards are supplementary only.

Public registration is **customer-only** (`POST /v1/auth/register/customer`). Drivers are OWNER-provisioned. Owners are bootstrapped via `make bootstrap-owner`.

Demo data: see [DEMO.md](./DEMO.md).

## Dependency rules

- `config/` owns external connections; never business logic.
- Modules do not open their own DB connections.
- `utilities/` must not import modules.
- Handlers do not execute SQL; repositories do not own workflows.
# addyatra-backend
