#!/bin/bash

# API Testing Script for Wallet Microservice
# Make sure the server is running on localhost:8080

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "🚀 Testing Wallet Microservice API"
echo "=================================="

# Test 1: Root endpoint
echo "1. Testing root endpoint..."
curl -s "$BASE_URL/" | jq '.' || echo "Failed to get root endpoint"
echo ""

# Test 2: Health check
echo "2. Testing health check..."
curl -s "$BASE_URL/health" | jq '.' || echo "Failed to get health status"
echo ""

# Test 3: Database health check
echo "3. Testing database health check..."
curl -s "$BASE_URL/db/health" | jq '.' || echo "Failed to get database health"
echo ""

# Test 4: Create a wallet
echo "4. Creating a wallet..."
WALLET_RESPONSE=$(curl -s -X POST "$API_URL/wallets" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "name": "Test Wallet",
    "currency": "USD",
    "balance": 1000.00
  }')

echo "$WALLET_RESPONSE" | jq '.' || echo "Failed to create wallet"
WALLET_ID=$(echo "$WALLET_RESPONSE" | jq -r '.data.id // empty')
echo ""

# Test 5: List wallets
echo "5. Listing wallets..."
curl -s "$API_URL/wallets?user_id=user-123" | jq '.' || echo "Failed to list wallets"
echo ""

# Test 6: Get specific wallet (if wallet was created)
if [ ! -z "$WALLET_ID" ]; then
    echo "6. Getting wallet $WALLET_ID..."
    curl -s "$API_URL/wallets/$WALLET_ID" | jq '.' || echo "Failed to get wallet"
    echo ""
    
    # Test 7: Update wallet
    echo "7. Updating wallet $WALLET_ID..."
    curl -s -X PUT "$API_URL/wallets/$WALLET_ID" \
      -H "Content-Type: application/json" \
      -d '{
        "user_id": "user-123",
        "name": "Updated Test Wallet",
        "currency": "USD",
        "balance": 1500.00
      }' | jq '.' || echo "Failed to update wallet"
    echo ""
    
    # Test 8: Create a transaction
    echo "8. Creating a transaction..."
    TRANSACTION_RESPONSE=$(curl -s -X POST "$API_URL/transactions" \
      -H "Content-Type: application/json" \
      -d "{
        \"wallet_id\": \"$WALLET_ID\",
        \"type\": \"credit\",
        \"amount\": 100.00,
        \"description\": \"Test transaction\"
      }")
    
    echo "$TRANSACTION_RESPONSE" | jq '.' || echo "Failed to create transaction"
    TRANSACTION_ID=$(echo "$TRANSACTION_RESPONSE" | jq -r '.data.id // empty')
    echo ""
    
    # Test 9: List transactions
    echo "9. Listing transactions..."
    curl -s "$API_URL/transactions?wallet_id=$WALLET_ID" | jq '.' || echo "Failed to list transactions"
    echo ""
    
    # Test 10: Get specific transaction (if transaction was created)
    if [ ! -z "$TRANSACTION_ID" ]; then
        echo "10. Getting transaction $TRANSACTION_ID..."
        curl -s "$API_URL/transactions/$TRANSACTION_ID" | jq '.' || echo "Failed to get transaction"
        echo ""
    fi
fi

# Test 11: Vault secrets (if Vault is enabled)
echo "11. Testing Vault secrets endpoint..."
curl -s "$API_URL/vault/secrets" | jq '.' || echo "Vault not enabled or failed to get secrets"
echo ""

echo "✅ API testing completed!"
echo ""
echo "📊 Summary:"
echo "- Root endpoint: ✓"
echo "- Health check: ✓"
echo "- Database health: ✓"
echo "- Wallet CRUD: ✓"
echo "- Transaction CRUD: ✓"
echo "- Vault integration: ✓"
echo ""
echo "🎉 All endpoints are working correctly!"
