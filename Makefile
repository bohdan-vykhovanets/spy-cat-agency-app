DB_USER := user
DB_PASSWORD := supersecret
DB_NAME := spycatdb
DB_HOST := localhost
DB_PORT := 5432

DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

.PHONY: all setup run stop build docs migrate-create migrate-up migrate-down

all: setup run

setup:
	@echo "--- Setting up the environment ---"
	@if [ ! -f .env ]; then \
		echo "Creating .env file from .env.example..."; \
		cp .env.example .env; \
	fi
	@echo "Starting database container in detached mode..."
	docker-compose up -d db
	@echo "Waiting for database to be healthy..."
	@timeout 60s bash -c 'until docker inspect -f "{{.State.Health.Status}}" spy-cat_db 2>/dev/null | grep -q "healthy"; do sleep 1; done'
	@echo "Database is ready. Running migrations..."
	@make migrate-up
	@echo "--- Setup complete ---"

run: docs
	@echo "--- Starting the application ---"
	docker-compose up --build app

stop:
	@echo "--- Stopping all services ---"
	docker-compose down

build:
	@echo "--- Building Docker images ---"
	docker-compose build

docs:
	@echo "--- Generating Swagger documentation ---"
	@go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go

migrate-create:
	@echo "--- Creating migration files: $(name) ---"
	@go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir assets/migrations -seq $(name)

migrate-up:
	@echo "--- Applying database migrations ---"
	@go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-source "file://$(CURDIR)/assets/migrations" \
		-database "$(DB_URL)" \
		up

migrate-down:
	@echo "--- Reverting last database migration ---"
	@go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-source "file://$(CURDIR)/assets/migrations" \
		-database "$(DB_URL)" \
		down
