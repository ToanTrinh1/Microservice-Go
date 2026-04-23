# =========================
# Config
# =========================
GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= postgres://postgres:1562002At!@localhost:5434/go-base
GOOSE_MIGRATION_DIR ?= sql/schema
GOOSE_TABLE ?= goose_migrations

# App name
APP_NAME ?= server

# Docker: dùng compose.yaml ở root (include environment/docker-compose-dev.yaml)
COMPOSE ?= docker compose

# Goose base command
GOOSE := GOOSE_DRIVER=$(GOOSE_DRIVER) GOOSE_DBSTRING=$(GOOSE_DBSTRING) \
         goose -dir=$(GOOSE_MIGRATION_DIR) -table=$(GOOSE_TABLE)

# =========================
# Docker commands
# =========================
docker_build:
	$(COMPOSE) up -d --build
	$(COMPOSE) ps

docker_up:
	$(COMPOSE) up -d
	$(COMPOSE) ps

docker_down docker_stop:
	$(COMPOSE) down

docker_logs:
	$(COMPOSE) logs -f

docker_ps:
	$(COMPOSE) ps

docker_restart:
	$(COMPOSE) restart

# Chạy Goose trong Docker (sau khi thêm migration mới; stack đã up)
docker_migrate:
	$(COMPOSE) run --rm migrate

# =========================
# Dev
# =========================
dev:
	$(HOME)/go/bin/air -c .air.toml

dev-run:
	go run ./cmd/$(APP_NAME)

build:
	go build -trimpath -ldflags='-s -w' -o ./tmp/$(APP_NAME) ./cmd/$(APP_NAME)

# Build with code obfuscation (anti-theft protection)
build-obf:
	$(HOME)/go/bin/garble -literals -tiny -seed=random build -trimpath -ldflags='-s -w' -o ./tmp/$(APP_NAME) ./cmd/$(APP_NAME)

# =========================
# Goose migration commands
# =========================

goose-up:
	$(GOOSE) up

goose-up-one:
	$(GOOSE) up-by-one

goose-down:
	$(GOOSE) down

goose-reset:
	$(GOOSE) reset

goose-status:
	$(GOOSE) status

goose-create:
	@read -p "Enter migration name: " name; \
	$(GOOSE) create $$name sql

sqlgen:
	sqlc generate

swag:
	$(HOME)/go/bin/swag init -g ./cmd/server/main.go -o ./cmd/swag/docs --parseDependency --parseInternal

wire:
	$(HOME)/go/bin/wire ./internal/wire

# =========================
# Testing
# =========================
test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# =========================
# Generate all
# =========================
generate: sqlgen wire swag
	@echo "All code generated successfully!"

# =========================
# Clean
# =========================
clean:
	rm -rf ./tmp
	rm -f coverage.out coverage.html

# =========================
# Phony
# =========================
.PHONY: docker_build docker_up docker_down docker_stop docker_logs docker_ps docker_restart docker_migrate \
        dev dev-run build build-obf \
        goose-up goose-down goose-reset goose-status goose-create \
        swag sqlgen wire test test-coverage generate clean
