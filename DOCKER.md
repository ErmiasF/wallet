# Docker Setup for Wallet Service

This document explains how to use Docker Compose to run the Wallet Service with all its dependencies.

## Prerequisites

- Docker and Docker Compose v2 installed
- Make (optional, for using Makefile commands)

## Quick Start

### Development Environment

1. **Start all services with hot reloading:**
   ```bash
   make dev
   # or
   docker compose -f docker-compose.dev.yml up --build
   ```

2. **Start with Vault initialization:**
   ```bash
   make dev-with-vault
   # or
   docker compose -f docker-compose.dev.yml --profile vault-init up --build
   ```

3. **Start services in background:**
   ```bash
   make dev-detached
   # or
   docker compose -f docker-compose.dev.yml up -d --build
   ```

4. **View logs:**
   ```bash
   make dev-logs
   # or
   docker compose -f docker-compose.dev.yml logs -f
   ```

### Production Environment

1. **Start production environment:**
   ```bash
   make prod
   # or
   docker compose -f docker-compose.prod.yml up -d --build
   ```

2. **View production logs:**
   ```bash
   make prod-logs
   # or
   docker compose -f docker-compose.prod.yml logs -f
   ```

## Services

### Development Services

- **wallet-app-dev**: Main application with Air for hot reloading
- **postgres**: PostgreSQL database
- **kafka**: Apache Kafka for event streaming
- **redis**: Redis for caching
- **vault**: HashiCorp Vault for secret management
- **migrate**: Database migration service (optional)

### Production Services

- **wallet-app-prod**: Production application
- **postgres**: PostgreSQL database
- **kafka**: Apache Kafka for event streaming
- **redis**: Redis for caching
- **vault**: HashiCorp Vault for secret management
- **nginx**: Reverse proxy and load balancer

## Database Migrations

### Run migrations:
```bash
make migrate-up
# or
make migrate-docker-up
```

### Create new migration:
```bash
make migrate-create
# Enter migration name when prompted
```

### Rollback migration:
```bash
make migrate-down
```

## SQLC Code Generation

### Generate Go code from SQL:
```bash
make sqlc-generate
# or
sqlc generate
```

### Validate SQL queries:
```bash
make sqlc-validate
# or
sqlc compile
```

## Vault Secret Management

### Setup Vault with secrets:
```bash
# Run the Vault setup script
./scripts/setup-vault.sh

# Or manually initialize Vault
make dev-vault-init
```

### Vault Commands:
```bash
make vault-status     # Check Vault status
make vault-secrets    # List all secrets
make vault-get-db     # Get database secrets
make vault-get-app    # Get application secrets
make vault-ui         # Open Vault UI
```

### Vault UI:
- URL: http://localhost:8200
- Token: `dev-token-123` (development)

### Environment Variables for Vault:
Create a `.env` file based on `env.vault-example` and update the values. The Vault initialization script will automatically store these secrets in Vault.

## Environment Configuration

### Development
- Uses `docker-compose.dev.yml`
- Environment variables are set in the compose file
- Hot reloading enabled with Air
- Debug logging enabled

### Production
- Uses `docker-compose.prod.yml`
- Environment variables should be set in `.env` file
- Optimized build with multi-stage Dockerfile
- Nginx reverse proxy included

## Useful Commands

### Service Management
```bash
# Start only infrastructure services
make services-up

# Stop infrastructure services
make services-down

# View infrastructure logs
make services-logs
```

### Health Checks
```bash
# Check all service health
make health
```

### Development Tools
```bash
# Install all development tools
make install-tools

# Setup development environment
make setup

# Quick start (setup + services + migrations)
make quick-start
```

### Database Operations
```bash
# Connect to database
make db-connect

# Reset database (drop and recreate)
make db-reset
```

## Ports

### Development
- Application: `8080`
- PostgreSQL: `5432`
- Kafka: `9092`
- Redis: `6379`
- Vault: `8200`

### Production
- Application: `8080` (internal)
- Nginx: `80`, `443`
- PostgreSQL: `5432`
- Kafka: `9092`
- Redis: `6379`
- Vault: `8200`

## Volumes

- `postgres_data`: PostgreSQL data persistence
- `redis_data`: Redis data persistence
- `vault_data`: Vault data persistence

## Networks

All services run on the `wallet-network` bridge network for internal communication.

## Troubleshooting

### Common Issues

1. **Port conflicts**: Make sure ports 5432, 8080, 9092, 6379, 8200 are not in use
2. **Permission issues**: Ensure Docker has proper permissions
3. **Volume issues**: Remove volumes if you need a clean start: `docker compose down -v`

### Clean Restart
```bash
# Stop and remove everything
make dev-stop
docker compose -f docker-compose.dev.yml down -v

# Start fresh
make dev
```

### View Service Status
```bash
# Check running containers
docker ps

# Check service health
make health
```

## Security Notes

- Development uses default passwords (change for production)
- Vault runs in dev mode (configure properly for production)
- SSL/TLS not configured (add for production)
- Update all default secrets and tokens for production use

