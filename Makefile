.PHONY: help install run build test clean db-setup db-migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	go mod download
	go mod tidy

run: ## Run the application
	go run main.go

build: ## Build the application
	go build -o bin/yt-context-backend main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

db-setup: ## Create database (PostgreSQL must be running)
	createdb youtube_context_db || echo "Database already exists"

db-migrate: ## Run database migrations
	psql -U postgres -d youtube_context_db -f database/migrations/001_create_channels_table.sql

dev: ## Run in development mode with auto-reload (requires air)
	air

docker-up: ## Start database with Docker
	docker run --name youtube-context-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=youtube_context_db -p 5432:5432 -d postgres:15

docker-down: ## Stop database Docker container
	docker stop youtube-context-postgres
	docker rm youtube-context-postgres
