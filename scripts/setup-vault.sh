#!/bin/bash

# Vault Setup Script for Wallet Service
set -e

echo "🔐 Setting up Vault for Wallet Service..."

# Check if .env file exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from vault example..."
    cp env.vault-example .env
    echo "✅ .env file created from env.vault-example"
    echo "⚠️  Please review and update the values in .env file"
    echo ""
fi

# Load environment variables
if [ -f .env ]; then
    echo "📋 Loading environment variables from .env..."
    export $(grep -v '^#' .env | xargs)
fi

# Start Vault and initialize it
echo "🚀 Starting Vault and initializing secrets..."

# Start Vault in background
echo "Starting Vault service..."
docker compose -f docker-compose.dev.yml up -d vault

# Wait for Vault to be ready
echo "⏳ Waiting for Vault to be ready..."
until curl -s http://localhost:8200/v1/sys/health > /dev/null 2>&1; do
    echo "Waiting for Vault..."
    sleep 2
done

echo "✅ Vault is ready!"

# Initialize Vault with secrets
echo "🔧 Initializing Vault with secrets..."
docker compose -f docker-compose.dev.yml --profile vault-init up vault-init

echo ""
echo "🎉 Vault setup complete!"
echo ""
echo "🔍 You can now:"
echo "  make vault-status     # Check Vault status"
echo "  make vault-secrets    # List all secrets"
echo "  make vault-get-db     # Get database secrets"
echo "  make vault-get-app    # Get application secrets"
echo "  make vault-ui         # Open Vault UI"
echo ""
echo "🌐 Vault UI: http://localhost:8200"
echo "🔑 Token: dev-token-123"
echo ""
echo "🚀 To start the full development environment:"
echo "  make dev-with-vault   # Start with Vault initialization"
echo "  make dev              # Start without Vault initialization"
