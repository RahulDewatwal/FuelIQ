# ─── FuelIQ Monorepo Makefile ──────────────────────────────────────────────────
# Usage: make <target>
# All targets work from the repo root.
# ──────────────────────────────────────────────────────────────────────────────

# Variables
GO       := go
API_DIR  := ./apps/api
SEED_DIR := ./scripts/seed
MIGRATE  := migrate
DB_URL   ?= postgres://fueliq:fueliq_secret@localhost:5432/fueliq?sslmode=disable
MIGRATE_PATH := ./migrations

.PHONY: help dev stop build test lint fmt vet migrate migrate-down migrate-status seed \
        install-tools sqlc-install sqlc-generate web-dev web-build clean

# ─── Default: print help ──────────────────────────────────────────────────────
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ─── Infrastructure ───────────────────────────────────────────────────────────
dev: ## Start PostgreSQL + Redis via Docker Compose
	docker compose up -d
	@echo "Waiting for services to be healthy..."
	@sleep 3
	@docker compose ps

stop: ## Stop all Docker Compose services
	docker compose down

# ─── Backend ──────────────────────────────────────────────────────────────────
build: ## Build the API binary to bin/api
	@mkdir -p bin
	$(GO) build -o bin/api $(API_DIR)/cmd/api/...
	@echo "Binary: bin/api"

run: ## Run the API locally (requires .env)
	@cp -n .env.example .env 2>/dev/null || true
	$(GO) run $(API_DIR)/cmd/api/...

test: ## Run all Go tests with race detector
	$(GO) test -race -coverprofile=coverage.out ./apps/api/...
	$(GO) tool cover -func=coverage.out

test-unit: ## Run fast unit tests (no Docker required)
	$(GO) test -race ./apps/api/internal/auth/... \
	              ./apps/api/internal/validator/... \
	              ./apps/api/internal/handler/... \
	              ./apps/api/internal/station/...

test-cover: ## Generate HTML coverage report and open in browser
	$(GO) test -race -coverprofile=coverage.out ./apps/api/...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

vet: ## Run go vet
	$(GO) vet ./apps/api/...

fmt: ## Format all Go code
	$(GO) fmt ./apps/api/...
	$(GO) fmt ./scripts/seed/...

lint: ## Run golangci-lint
	golangci-lint run ./apps/api/...

# ─── Database Migrations ──────────────────────────────────────────────────────
migrate: ## Apply all pending up migrations
	$(MIGRATE) -path $(MIGRATE_PATH) -database "$(DB_URL)" up
	@echo "Migrations applied."

migrate-down: ## Roll back the last migration
	$(MIGRATE) -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

migrate-status: ## Show current migration version
	$(MIGRATE) -path $(MIGRATE_PATH) -database "$(DB_URL)" version

migrate-reset: ## Roll back ALL migrations (dev only!)
	$(MIGRATE) -path $(MIGRATE_PATH) -database "$(DB_URL)" drop -f

# ─── Seed ────────────────────────────────────────────────────────────────────
seed: ## Insert seed data (operators, roles, permissions)
	$(GO) run $(SEED_DIR)/seed.go

# ─── Frontend ────────────────────────────────────────────────────────────────
web-dev: ## Start the Next.js dev server
	cd apps/web && npm run dev

web-build: ## Build the Next.js production bundle
	cd apps/web && npm run build

web-install: ## Install frontend dependencies
	cd apps/web && npm ci

# ─── Tooling ─────────────────────────────────────────────────────────────────
install-tools: ## Install golang-migrate, golangci-lint, swag
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest

sqlc-install: ## Install sqlc code generator
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

sqlc-generate: ## Regenerate sqlc Go code from SQL queries (requires running Postgres)
	cd apps/api && sqlc generate

# ─── Cleanup ─────────────────────────────────────────────────────────────────
clean: ## Remove build artifacts
	rm -rf bin/ coverage.out apps/web/.next apps/web/out
