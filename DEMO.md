# AddYatra demo environment

## Initialize

```bash
cd backend
cp .env.example .env
docker compose up -d
make db-setup
make migrate
make bootstrap-owner
make seed
make run
```

## Demo credentials

Shared password for all seeded demo users: `Demo@12345`

| Role | Email |
| --- | --- |
| OWNER (seeded) | `owner@demo.addyatra.in` |
| OWNER (bootstrap) | value of `BOOTSTRAP_OWNER_EMAIL` |
| DRIVER | `driver1@demo.addyatra.in` … `driver3@demo.addyatra.in` |
| CUSTOMER | `neha.gupta@demo.addyatra.in` … `manish.tiwari@demo.addyatra.in` |

Bootstrap owner password comes from `BOOTSTRAP_OWNER_PASSWORD` (never logged).

## Auth endpoints

| Method | Path | Access |
| --- | --- | --- |
| POST | `/v1/auth/register/customer` | Public (always CUSTOMER) |
| POST | `/v1/auth/register/driver` | OWNER |
| POST | `/v1/auth/register/owner` | OWNER |
| POST | `/v1/auth/login` | Public |

Owner bootstrap: `make bootstrap-owner`

## Analytics

| Method | Path | Access |
| --- | --- | --- |
| GET | `/v1/analytics/owner/summary?range=30d` | OWNER |
| GET | `/v1/analytics/customer/summary?range=30d` | CUSTOMER (or OWNER) |

Presets: `7d`, `14d`, `30d`, `3m`, `6m`, `1y`, or `from`/`to` (`YYYY-MM-DD`).

### Revenue rules

- Include: `succeeded` and `refunded` payments with `paid_at` in range
- Amount: `amount_cents - refunded_cents`
- Exclude: `pending`, `failed`
