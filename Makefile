.PHONY: help run watch build clean test test-integration lint migrate-up migrate-down seed install-tools

# Variables
APP_NAME=ecommerce-backend
MAIN_PATH=./cmd/main.go
SEED_PATH=./scripts/seed.go
BUILD_DIR=./bin
MIGRATIONS_DIR=./migrations

# Database connection (override with env vars)
DB_HOST ?= localhost
DB_PORT ?= 3306
DB_USER ?= root
DB_PASSWORD ?=
DB_NAME ?= ecommerce

# MySQL connection string for golang-migrate
DATABASE_URL = "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)"

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-tools: ## Install required development tools
	@echo "Installing development tools..."
	go install github.com/air-verse/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✓ Tools installed"

run: ## Run the application
	@echo "Running application..."
	go run $(MAIN_PATH)

watch: ## Run the application with hot reload (requires air)
	@echo "Starting hot reload with Air..."
	air

build: ## Build the application
	@echo "Building application..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "✓ Build complete: $(BUILD_DIR)/$(APP_NAME)"

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "✓ Clean complete"

test: ## Run unit tests
	@echo "Running unit tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "✓ Tests complete"

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v -tags=integration ./test/...
	@echo "✓ Integration tests complete"

lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run ./...
	@echo "✓ Lint complete"

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Format complete"

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...
	@echo "✓ Vet complete"

tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	go mod tidy
	@echo "✓ Tidy complete"

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	migrate -path $(MIGRATIONS_DIR) -database $(DATABASE_URL) up
	@echo "✓ Migrations complete"

migrate-down: ## Run database migrations down
	@echo "Running migrations down..."
	migrate -path $(MIGRATIONS_DIR) -database $(DATABASE_URL) down
	@echo "✓ Migrations rolled back"

migrate-create: ## Create a new migration (usage: make migrate-create name=migration_name)
	@if [ -z "$(name)" ]; then \
		echo "Error: name is required. Usage: make migrate-create name=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)..."
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)
	@echo "✓ Migration created"

seed: ## Seed the database with sample data
	@echo "Seeding database..."
	go run $(SEED_PATH)
	@echo "✓ Database seeded"

db-reset: migrate-down migrate-up seed ## Reset database (down, up, seed)
	@echo "✓ Database reset complete"

docker-db: ## Start MySQL database in Docker
	@echo "Starting MySQL in Docker..."
	docker run --name ecommerce-mysql \
		-e MYSQL_ROOT_PASSWORD=rootpassword \
		-e MYSQL_DATABASE=ecommerce \
		-p 3306:3306 \
		-d mysql:8.0
	@echo "✓ MySQL started on port 3306"

docker-db-stop: ## Stop MySQL Docker container
	@echo "Stopping MySQL container..."
	docker stop ecommerce-mysql
	docker rm ecommerce-mysql
	@echo "✓ MySQL container stopped"

all: fmt vet lint test build ## Run all checks and build

.DEFAULT_GOAL := help
