# Makefile for Wallet Service
.PHONY: help build run test clean docker-build docker-run docker-stop migrate-up migrate-down migrate-create sqlc-generate sqlc-validate dev prod logs swagger-generate swagger-serve

# Default target
help: ## Show this help message
	@echo "Wallet Service - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Variables
DOCKER_COMPOSE_DEV = docker compose -f docker-compose.dev.yml
DOCKER_COMPOSE_PROD = docker compose -f docker-compose.prod.yml
DB_URL = postgres://wallet_user:wallet_password@localhost:5432/wallet_db?sslmode=disable
MIGRATION_PATH = db/migrations
QUERIES_PATH = db/queries

# Development Commands
dev: ## Start development environment with hot reloading
	@echo "🚀 Starting development environment..."
	$(DOCKER_COMPOSE_DEV) up --build

dev-detached: ## Start development environment in background
	@echo "🚀 Starting development environment in background..."
	$(DOCKER_COMPOSE_DEV) up -d --build

dev-with-vault: ## Start development environment with Vault initialization
	@echo "🚀 Starting development environment with Vault initialization..."
	$(DOCKER_COMPOSE_DEV) --profile vault-init up --build

dev-vault-init: ## Initialize Vault with secrets
	@echo "🔐 Initializing Vault with secrets..."
	$(DOCKER_COMPOSE_DEV) --profile vault-init up vault-init

dev-stop: ## Stop development environment
	@echo "🛑 Stopping development environment..."
	$(DOCKER_COMPOSE_DEV) down

dev-logs: ## Show development environment logs
	$(DOCKER_COMPOSE_DEV) logs -f

dev-shell: ## Open shell in development container
	$(DOCKER_COMPOSE_DEV) exec wallet-app-dev sh

# Production Commands
prod: ## Start production environment
	@echo "🚀 Starting production environment..."
	$(DOCKER_COMPOSE_PROD) up -d --build

prod-stop: ## Stop production environment
	@echo "🛑 Stopping production environment..."
	$(DOCKER_COMPOSE_PROD) down

prod-logs: ## Show production environment logs
	$(DOCKER_COMPOSE_PROD) logs -f

prod-shell: ## Open shell in production container
	$(DOCKER_COMPOSE_PROD) exec wallet-app-prod sh

# Database Migration Commands
migrate-create: ## Create a new migration file
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir $(MIGRATION_PATH) -seq $$name

migrate-up: ## Run database migrations
	@echo "📊 Running database migrations..."
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" up

migrate-down: ## Rollback database migrations
	@echo "📊 Rolling back database migrations..."
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" down 1

migrate-force: ## Force migration version
	@read -p "Enter version to force: " version; \
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" force $$version

migrate-version: ## Show current migration version
	migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" version

migrate-docker-up: ## Run migrations using Docker
	@echo "📊 Running database migrations with Docker..."
	$(DOCKER_COMPOSE_DEV) run --rm migrate

# SQLC Commands
sqlc-generate: ## Generate Go code from SQL queries
	@echo "🔧 Generating Go code from SQL queries..."
	sqlc generate

sqlc-validate: ## Validate SQL queries
	@echo "🔍 Validating SQL queries..."
	sqlc compile

sqlc-diff: ## Show differences between generated and current code
	@echo "📋 Showing SQLC differences..."
	sqlc diff

# Swagger Commands
swagger-generate: ## Generate Swagger documentation
	@echo "📚 Generating Swagger documentation..."
	swag init -g cmd/main.go -o docs
	@echo "✅ Swagger documentation generated successfully!"

swagger-serve: ## Serve Swagger documentation locally
	@echo "🌐 Serving Swagger documentation at http://localhost:8080/swagger/index.html"
	@echo "Make sure the application is running first with 'make dev'"

# Build Commands
build: ## Build the application
	@echo "🔨 Building application..."
	go build -o bin/wallet-server ./cmd

build-linux: ## Build for Linux
	@echo "🔨 Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/wallet-server-linux ./cmd

run: ## Run the application locally
	@echo "🚀 Running application locally..."
	go run ./cmd

test: ## Run tests
	@echo "🧪 Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "🧪 Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

benchmark: ## Run benchmarks
	@echo "⚡ Running benchmarks..."
	go test -bench=. ./...

# Docker Commands
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t wallet-service .

docker-run: ## Run Docker container
	@echo "🐳 Running Docker container..."
	docker run -p 8080:8080 --env-file .env wallet-service

docker-stop: ## Stop all Docker containers
	@echo "🛑 Stopping Docker containers..."
	docker stop $$(docker ps -q --filter ancestor=wallet-service) 2>/dev/null || true

# Utility Commands
clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	rm -rf tmp/
	rm -f coverage.out coverage.html
	go clean

deps: ## Download dependencies
	@echo "📦 Downloading dependencies..."
	go mod download
	go mod tidy

deps-update: ## Update dependencies
	@echo "📦 Updating dependencies..."
	go get -u ./...
	go mod tidy

fmt: ## Format code
	@echo "🎨 Formatting code..."
	go fmt ./...

lint: ## Run linter
	@echo "🔍 Running linter..."
	golangci-lint run

vet: ## Run go vet
	@echo "🔍 Running go vet..."
	go vet ./...

# Database Commands
db-connect: ## Connect to database
	@echo "🗄️ Connecting to database..."
	psql "$(DB_URL)"

db-reset: ## Reset database (drop and recreate)
	@echo "🗄️ Resetting database..."
	$(DOCKER_COMPOSE_DEV) down -v
	$(DOCKER_COMPOSE_DEV) up -d postgres
	sleep 5
	$(MAKE) migrate-up

# Service Management
services-up: ## Start only infrastructure services
	@echo "🚀 Starting infrastructure services..."
	$(DOCKER_COMPOSE_DEV) up -d postgres kafka redis vault

services-down: ## Stop infrastructure services
	@echo "🛑 Stopping infrastructure services..."
	$(DOCKER_COMPOSE_DEV) stop postgres kafka redis vault

services-logs: ## Show infrastructure services logs
	$(DOCKER_COMPOSE_DEV) logs -f postgres kafka redis vault

# Vault Commands
vault-status: ## Check Vault status
	@echo "🔐 Checking Vault status..."
	@curl -s http://localhost:8200/v1/sys/health | jq . || echo "Vault not responding"

vault-secrets: ## List all secrets in Vault
	@echo "🔍 Listing Vault secrets..."
	@export VAULT_ADDR=http://localhost:8200 && \
	export VAULT_TOKEN=dev-token-123 && \
	vault kv list secret/data/wallet/ || echo "No secrets found"

vault-get-db: ## Get database secrets from Vault
	@echo "🗄️ Getting database secrets from Vault..."
	@export VAULT_ADDR=http://localhost:8200 && \
	export VAULT_TOKEN=dev-token-123 && \
	vault kv get secret/data/wallet/database

vault-get-app: ## Get application secrets from Vault
	@echo "🔑 Getting application secrets from Vault..."
	@export VAULT_ADDR=http://localhost:8200 && \
	export VAULT_TOKEN=dev-token-123 && \
	vault kv get secret/data/wallet/app

vault-ui: ## Open Vault UI in browser
	@echo "🌐 Opening Vault UI..."
	@echo "Vault UI: http://localhost:8200"
	@echo "Token: dev-token-123"
	@which xdg-open > /dev/null && xdg-open http://localhost:8200 || echo "Please open http://localhost:8200 in your browser"

kafka-ui: ## Open Kafka UI in browser
	@echo "📊 Opening Kafka UI..."
	@echo "Kafka UI: http://localhost:8081"
	@echo "Cluster: wallet-cluster"
	@which xdg-open > /dev/null && xdg-open http://localhost:8081 || echo "Please open http://localhost:8081 in your browser"

# Health Checks
health: ## Check service health
	@echo "🏥 Checking service health..."
	@echo "Application:"
	@curl -s http://localhost:8080/health | jq . || echo "Application not responding"
	@echo ""
	@echo "Database:"
	@curl -s http://localhost:8080/db/health | jq . || echo "Database health check failed"
	@echo ""
	@echo "Vault:"
	@curl -s http://localhost:8200/v1/sys/health | jq . || echo "Vault not responding"
	@echo ""
	@echo "Kafka UI:"
	@curl -s http://localhost:8081/actuator/health | jq . || echo "Kafka UI not responding"

# Development Tools
install-tools: ## Install development tools
	@echo "🛠️ Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Environment Setup
setup: install-tools ## Setup development environment
	@echo "🔧 Setting up development environment..."
	@if [ ! -f .env ]; then cp env.vault-example .env; fi
	@echo "✅ Development environment setup complete!"

# Test Commands
test-docker: ## Test Docker Compose v2 setup
	@echo "🧪 Testing Docker Compose v2 setup..."
	./scripts/test-docker-compose.sh

# Quick Commands
quick-start: setup services-up migrate-up ## Quick start for development
	@echo "🚀 Quick start complete! Run 'make dev' to start the application."

quick-stop: dev-stop services-down ## Quick stop for development
	@echo "🛑 Quick stop complete!"

# Help for specific categories
help-dev: ## Show development commands
	@echo "Development Commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep -E "(dev|run|build|test)" | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

help-db: ## Show database commands
	@echo "Database Commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep -E "(migrate|db-|sqlc)" | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

help-docker: ## Show Docker commands
	@echo "Docker Commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | grep -E "(docker|prod|dev)" | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

