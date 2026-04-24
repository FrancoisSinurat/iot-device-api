# ============================================================
# IoT Device API – Makefile
# ============================================================

.PHONY: help run air build test tidy docker-up docker-down migrate

APP_NAME = iot-device-api
MAIN     = ./cmd/api

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ── Local development ──────────────────────────────────────────────────────────
run: ## Run the API locally (requires .env)
	go run $(MAIN)

air: ## Run the API with hot reload (requires `go install github.com/air-verse/air@latest`)
	air

build: ## Build the binary
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/$(APP_NAME) $(MAIN)

tidy: ## Tidy and vendor modules
	go mod tidy

test: ## Run all tests
	go test ./... -race -cover

lint: ## Run golangci-lint
	golangci-lint run ./...

# ── Database ───────────────────────────────────────────────────────────────────
DB_URL ?= postgres://postgres:postgres@localhost:5432/iot_devices?sslmode=disable

migrate: ## Apply all migrations
	psql "$(DB_URL)" -f migrations/001_init.sql
	psql "$(DB_URL)" -f migrations/002_seed.sql

# ── Docker ─────────────────────────────────────────────────────────────────────
docker-up: ## Start all containers
	docker compose up --build -d

docker-down: ## Stop and remove containers
	docker compose down

docker-logs: ## Tail API container logs
	docker compose logs -f api
