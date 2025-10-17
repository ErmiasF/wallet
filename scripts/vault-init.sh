#!/bin/bash

# Vault Initialization Script
set -e

echo "🔐 Initializing Vault with secrets..."

# Wait for Vault to be ready
echo "⏳ Waiting for Vault to be ready..."
until curl -s http://localhost:8200/v1/sys/health > /dev/null 2>&1; do
    echo "Waiting for Vault..."
    sleep 2
done

echo "✅ Vault is ready!"

# Set Vault environment variables
export VAULT_ADDR="http://localhost:8200"
export VAULT_TOKEN="${VAULT_TOKEN:-dev-token-123}"

# Enable KV secrets engine if not already enabled
echo "🔧 Enabling KV secrets engine..."
vault secrets enable -path=secret kv-v2 || echo "KV secrets engine already enabled"

# Function to set secret if value is provided
set_secret_if_provided() {
    local path="$1"
    local key="$2"
    local value="$3"
    
    if [ -n "$value" ] && [ "$value" != "" ]; then
        echo "📝 Setting secret: $path/$key"
        vault kv put "$path" "$key"="$value"
    else
        echo "⚠️  Skipping $path/$key (no value provided)"
    fi
}

# Database secrets
echo "🗄️ Setting database secrets..."
set_secret_if_provided "secret/data/wallet/database" "host" "${POSTGRES_HOST:-localhost}"
set_secret_if_provided "secret/data/wallet/database" "database" "${POSTGRES_DATABASE_NAME:-wallet_db}"
set_secret_if_provided "secret/data/wallet/database" "username" "${POSTGRES_USERNAME:-wallet_user}"
set_secret_if_provided "secret/data/wallet/database" "password" "${POSTGRES_PASSWORD:-wallet_password}"
set_secret_if_provided "secret/data/wallet/database" "port" "${POSTGRES_PORT:-5432}"

# Redis secrets
echo "🔴 Setting Redis secrets..."
set_secret_if_provided "secret/data/wallet/redis" "host" "${REDIS_HOST:-localhost}"
set_secret_if_provided "secret/data/wallet/redis" "port" "${REDIS_PORT:-6379}"
set_secret_if_provided "secret/data/wallet/redis" "password" "${REDIS_PASSWORD:-}"

# Kafka secrets
echo "📨 Setting Kafka secrets..."
set_secret_if_provided "secret/data/wallet/kafka" "brokers" "${KAFKA_BROKERS:-localhost:9092}"
set_secret_if_provided "secret/data/wallet/kafka" "topic" "${KAFKA_TOPIC:-wallet-events}"
set_secret_if_provided "secret/data/wallet/kafka" "security_protocol" "${KAFKA_SECURITY_PROTOCOL:-PLAINTEXT}"

# Application secrets
echo "🔑 Setting application secrets..."
set_secret_if_provided "secret/data/wallet/app" "jwt_secret" "${JWT_SECRET:-dev-jwt-secret-key}"
set_secret_if_provided "secret/data/wallet/app" "encryption_key" "${ENCRYPTION_KEY:-dev-encryption-key-32-chars-long}"
set_secret_if_provided "secret/data/wallet/app" "host" "${HOST:-localhost}"
set_secret_if_provided "secret/data/wallet/app" "port" "${PORT:-8080}"

# API secrets (if provided)
echo "🌐 Setting API secrets..."
set_secret_if_provided "secret/data/wallet/api" "api_key" "${API_KEY:-}"
set_secret_if_provided "secret/data/wallet/api" "api_secret" "${API_SECRET:-}"

# External service secrets
echo "🔗 Setting external service secrets..."
set_secret_if_provided "secret/data/wallet/external" "webhook_url" "${WEBHOOK_URL:-}"
set_secret_if_provided "secret/data/wallet/external" "webhook_secret" "${WEBHOOK_SECRET:-}"
set_secret_if_provided "secret/data/wallet/external" "payment_gateway_key" "${PAYMENT_GATEWAY_KEY:-}"
set_secret_if_provided "secret/data/wallet/external" "payment_gateway_secret" "${PAYMENT_GATEWAY_SECRET:-}"

# List all secrets for verification
echo "📋 Listing all secrets in Vault..."
vault kv list secret/data/wallet/ || echo "No secrets found"

echo "✅ Vault initialization complete!"
echo ""
echo "🔍 You can verify secrets by running:"
echo "  vault kv get secret/data/wallet/database"
echo "  vault kv get secret/data/wallet/app"
echo ""
echo "🌐 Vault UI available at: http://localhost:8200"
echo "🔑 Token: $VAULT_TOKEN"






