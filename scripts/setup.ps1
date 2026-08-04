# FuelIQ Local Setup Script (PowerShell)
# Run this once after cloning: .\scripts\setup.ps1
# Requires: Go 1.22+, Docker Desktop, Node.js 22+

$ErrorActionPreference = "Stop"

function Write-Step($msg) { Write-Host "`n==> $msg" -ForegroundColor Cyan }
function Write-OK($msg)   { Write-Host "  OK  $msg" -ForegroundColor Green }
function Write-Err($msg)  { Write-Host "  ERR $msg" -ForegroundColor Red; exit 1 }

Write-Host @"

  ___         _ ___ ___
 | __|  _ ___| |_ _/ _ \
 | _| || / -_) || | (_) |
 |_| \_,_\___|_|___\__\_\  Local Setup

"@ -ForegroundColor Yellow

# ─── 1. Prerequisites ─────────────────────────────────────────────────────────
Write-Step "Checking prerequisites"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Err "Go is not in PATH. Install from https://go.dev/dl/"
}
Write-OK "Go $(go version)"

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Err "Docker is not in PATH. Install Docker Desktop from https://docker.com"
}
Write-OK "Docker found"

if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
    Write-Err "Node.js is not in PATH. Install from https://nodejs.org"
}
Write-OK "Node.js $(node --version)"

# ─── 2. Copy environment file ─────────────────────────────────────────────────
Write-Step "Setting up environment"

if (-not (Test-Path ".env")) {
    Copy-Item ".env.example" ".env"
    Write-OK ".env created from .env.example — edit values as needed"
} else {
    Write-OK ".env already exists — skipping"
}

if (-not (Test-Path "apps\web\.env.local")) {
    Copy-Item "apps\web\.env.local.example" "apps\web\.env.local"
    Write-OK "apps/web/.env.local created"
} else {
    Write-OK "apps/web/.env.local already exists — skipping"
}

# ─── 3. Install Go dependencies ───────────────────────────────────────────────
Write-Step "Installing Go dependencies"
Set-Location apps\api
go mod download
Set-Location ..\..
Write-OK "Go modules ready"

# ─── 4. Install Node dependencies ────────────────────────────────────────────
Write-Step "Installing frontend dependencies"
Set-Location apps\web
npm ci
Set-Location ..\..
Write-OK "Node modules installed"

# ─── 5. Start Docker services ────────────────────────────────────────────────
Write-Step "Starting Docker services (PostgreSQL + Redis)"
docker compose up -d

Write-Host "  Waiting 10s for services to be healthy..." -ForegroundColor DarkGray
Start-Sleep -Seconds 10
docker compose ps
Write-OK "Services started"

# ─── 6. Install golang-migrate ───────────────────────────────────────────────
Write-Step "Installing golang-migrate"
$migrateExists = Get-Command migrate -ErrorAction SilentlyContinue
if (-not $migrateExists) {
    go install -tags "postgres" github.com/golang-migrate/migrate/v4/cmd/migrate@latest
    Write-OK "golang-migrate installed"
} else {
    Write-OK "golang-migrate already installed"
}

# ─── 7. Run migrations ───────────────────────────────────────────────────────
Write-Step "Running database migrations"
$dbUrl = "postgres://fueliq:fueliq_secret@localhost:5432/fueliq?sslmode=disable"
migrate -path ./migrations -database $dbUrl up
Write-OK "Migrations applied"

# ─── 8. Run seed ─────────────────────────────────────────────────────────────
Write-Step "Seeding reference data"
go run scripts\seed\seed.go
Write-OK "Seed complete"

# ─── Done ────────────────────────────────────────────────────────────────────
Write-Host @"

Setup complete! Next steps:

  Start the API:      go run apps/api/cmd/api/...
  Start the web:      cd apps/web && npm run dev
  Health check:       curl http://localhost:8080/v1/health

"@ -ForegroundColor Green
