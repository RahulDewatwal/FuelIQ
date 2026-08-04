# FuelIQ

**India's Real-Time CNG Queue Intelligence Platform — Starting with Delhi NCR / Gurgaon**

FuelIQ tells CNG drivers the *fastest* station to refuel at right now — not the nearest one — by predicting total trip time: drive time + queue wait + fill time.

---

## Monorepo Structure

```
fueliq/
├── apps/
│   ├── api/          # Go REST API (chi, pgx, Redis)
│   └── web/          # Next.js 15 frontend (TypeScript, Tailwind, shadcn/ui)
├── migrations/       # golang-migrate SQL migrations
├── packages/
│   └── types/        # Shared TypeScript types
└── scripts/
    ├── postgres/      # PostgreSQL Docker init scripts
    └── seed/          # Reference data seed script (Go)
```

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.22+, chi, pgx/v5, redis/go-redis/v9 |
| Database | PostgreSQL 16 + PostGIS |
| Cache | Redis 7 |
| Migrations | golang-migrate |
| Query gen | sqlc |
| Frontend | Next.js 15, TypeScript, Tailwind CSS, shadcn/ui |
| Auth | Firebase Authentication |
| Maps | Google Maps Platform |
| Infrastructure | Docker Compose (local), Railway (API), Vercel (web) |
| Monitoring | Sentry |
| Analytics | PostHog |

---

## Local Development

### Prerequisites

| Tool | Version | Install |
|---|---|---|
| Go | 1.22+ | https://go.dev/dl/ |
| Docker Desktop | Latest | https://docker.com |
| Node.js | 22+ | https://nodejs.org |

### Quick Start (PowerShell)

```powershell
# 1. Clone and enter the repo
git clone https://github.com/RahulDewatwal/FuelIQ.git
cd FuelIQ

# 2. One-command setup (copies .env, starts Docker, runs migrations, seeds DB)
.\scripts\setup.ps1

# 3. Start the API (in a new terminal)
go run apps/api/cmd/api/...

# 4. Start the frontend (in another terminal)
cd apps/web && npm run dev
```

### Manual Setup

```powershell
# Copy environment files
Copy-Item .env.example .env
Copy-Item apps\web\.env.local.example apps\web\.env.local

# Start infrastructure
docker compose up -d

# Install Go dependencies
cd apps/api && go mod download && cd ../..

# Install frontend dependencies
cd apps/web && npm ci && cd ../..

# Install golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run database migrations
migrate -path ./migrations -database "postgres://fueliq:fueliq_secret@localhost:5432/fueliq?sslmode=disable" up

# Seed reference data
go run scripts/seed/seed.go
```

---

## Make Commands

```bash
make help           # Show all available commands
make dev            # Start PostgreSQL + Redis via Docker Compose
make stop           # Stop Docker services
make build          # Build API binary → bin/api
make run            # Run API locally
make test           # Run all Go tests with race detection
make lint           # Run golangci-lint
make fmt            # Format all Go code
make migrate        # Apply pending migrations
make migrate-down   # Roll back last migration
make migrate-status # Show current migration version
make seed           # Insert reference data
make web-dev        # Start Next.js dev server
make web-build      # Build Next.js production bundle
make install-tools  # Install golang-migrate + golangci-lint
make sqlc-generate  # Regenerate sqlc Go code
make clean          # Remove build artifacts
```

---

## API

Base URL (local): `http://localhost:8080`

### Health Check

```bash
curl http://localhost:8080/v1/health
```

```json
{
  "status": "ok",
  "version": "1.0.0",
  "timestamp": "2026-08-05T00:00:00Z",
  "checks": {
    "postgres": "ok",
    "redis": "ok"
  }
}
```

All API errors follow [RFC 7807 Problem Details](https://www.rfc-editor.org/rfc/rfc7807):

```json
{
  "type": "https://api.fueliq.in/errors/validation",
  "title": "Validation Error",
  "status": 400,
  "instance": "/v1/stations/nearby",
  "trace_id": "uuid-here"
}
```

---

## Database Migrations

Migrations live in `migrations/` and follow the naming convention:

```
000001_init_extensions.up.sql
000001_init_extensions.down.sql
000002_init_roles.up.sql
000002_init_roles.down.sql
```

Every `up` migration has a corresponding `down` migration for safe rollbacks.

---

## Environment Variables

See [`.env.example`](.env.example) for the full list of backend variables.  
See [`apps/web/.env.local.example`](apps/web/.env.local.example) for frontend variables.

---

## Milestones

| # | Milestone | Status |
|---|---|---|
| 0 | Project foundation (monorepo, Docker, CI, health endpoint) | ✅ Complete |
| 1 | Database schema, station CRUD, user auth (Firebase) | 🔜 Next |
| 2 | Prediction engine (rule-based heuristics) | — |
| 3 | Mobile-optimized frontend + maps | — |
| 4 | Telemetry ingestion + visit detection | — |
| 5 | Admin panel + production deployment | — |

---

## Contributing

1. Create a branch from `main`
2. Run `go vet ./...` and `go test ./...` before pushing
3. All PRs must pass the CI pipeline (`.github/workflows/ci.yml`)
4. Never commit `.env` files or API keys

---

## License

Private — All rights reserved. © 2026 FuelIQ
