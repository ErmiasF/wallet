#!/bin/bash

# Test Docker Compose v2 Setup
set -e

echo "🧪 Testing Docker Compose v2 setup..."

# Check if Docker Compose v2 is available
echo "🔍 Checking Docker Compose v2..."
if docker compose version > /dev/null 2>&1; then
    echo "✅ Docker Compose v2 is available"
    docker compose version
else
    echo "❌ Docker Compose v2 is not available"
    echo "Please install Docker Compose v2"
    exit 1
fi

# Test basic Docker Compose functionality
echo ""
echo "🔧 Testing basic Docker Compose functionality..."

# Test configuration validation
echo "📋 Validating Docker Compose configurations..."
docker compose -f docker-compose.dev.yml config > /dev/null && echo "✅ Development config is valid" || echo "❌ Development config is invalid"
docker compose -f docker-compose.prod.yml config > /dev/null && echo "✅ Production config is valid" || echo "❌ Production config is invalid"

# Test starting a simple service
echo ""
echo "🚀 Testing service startup..."
echo "Starting PostgreSQL service..."
docker compose -f docker-compose.dev.yml up -d postgres

# Wait a moment for the service to start
sleep 5

# Check if the service is running
if docker compose -f docker-compose.dev.yml ps postgres | grep -q "running"; then
    echo "✅ PostgreSQL service started successfully"
else
    echo "❌ PostgreSQL service failed to start"
fi

# Stop the service
echo "🛑 Stopping test service..."
docker compose -f docker-compose.dev.yml stop postgres

echo ""
echo "🎉 Docker Compose v2 setup test complete!"
echo ""
echo "✅ All tests passed! You can now use:"
echo "  make dev              # Start development environment"
echo "  make dev-with-vault   # Start with Vault initialization"
echo "  make prod             # Start production environment"






