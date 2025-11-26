#!/bin/bash

# Wallet Service Setup Script
set -e

echo "🚀 Setting up Wallet Service..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! docker compose version &> /dev/null; then
    echo "❌ Docker Compose v2 is not installed. Please install Docker Compose v2 first."
    exit 1
fi

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from vault example..."
    cp env.vault-example .env
    echo "✅ .env file created from env.vault-example. Please review and update the values."
fi

# Install Go tools
echo "🛠️ Installing Go development tools..."
go install github.com/cosmtrek/air@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Download Go dependencies
echo "📦 Downloading Go dependencies..."
go mod download
go mod tidy

# Generate sqlc code
echo "🔧 Generating SQLC code..."
sqlc generate

# Create necessary directories
echo "📁 Creating necessary directories..."
mkdir -p bin tmp logs

# Set up database
echo "🗄️ Setting up database..."
docker compose -f docker-compose.dev.yml up -d postgres

# Wait for database to be ready
echo "⏳ Waiting for database to be ready..."
sleep 10

# Run migrations
echo "📊 Running database migrations..."
migrate -path db/migrations -database "postgres://wallet_user:wallet_password@localhost:5432/wallet_db?sslmode=disable" up

# Setup Vault (optional)
echo ""
read -p "🔐 Do you want to set up Vault with secrets? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🔐 Setting up Vault..."
    ./scripts/setup-vault.sh
else
    echo "⏭️  Skipping Vault setup. You can run './scripts/setup-vault.sh' later."
fi

echo "✅ Setup complete!"
echo ""
echo "🎉 You can now run:"
echo "  make dev              # Start development environment"
echo "  make dev-with-vault   # Start with Vault initialization"
echo "  make dev-logs         # View logs"
echo "  make health           # Check service health"
echo "  make vault-ui         # Open Vault UI (if Vault is set up)"
echo ""
echo "📚 For more commands, run: make help"

