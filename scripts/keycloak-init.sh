#!/bin/bash

# Keycloak Initialization Script
# This script sets up the wallet realm, client, and roles in Keycloak

set -e

KEYCLOAK_URL="${KEYCLOAK_URL:-http://localhost:8090}"
KEYCLOAK_ADMIN="${KEYCLOAK_ADMIN:-admin}"
KEYCLOAK_ADMIN_PASSWORD="${KEYCLOAK_ADMIN_PASSWORD:-admin123}"
REALM_NAME="${KEYCLOAK_REALM:-wallet-realm}"
CLIENT_ID="${KEYCLOAK_CLIENT_ID:-wallet-service}"
CLIENT_SECRET="${KEYCLOAK_CLIENT_SECRET:-wallet-service-secret}"

echo "🔐 Starting Keycloak initialization..."
echo "Keycloak URL: $KEYCLOAK_URL"
echo "Realm: $REALM_NAME"
echo "Client ID: $CLIENT_ID"

# Wait for Keycloak to be ready
echo "⏳ Waiting for Keycloak to be ready..."
until curl -f -s "${KEYCLOAK_URL}/health/ready" > /dev/null 2>&1; do
    echo "   Waiting for Keycloak..."
    sleep 5
done
echo "✅ Keycloak is ready!"

# Get admin access token
echo "🔑 Getting admin access token..."
ADMIN_TOKEN=$(curl -s -X POST "${KEYCLOAK_URL}/realms/master/protocol/openid-connect/token" \
    -H "Content-Type: application/x-www-form-urlencoded" \
    -d "username=${KEYCLOAK_ADMIN}" \
    -d "password=${KEYCLOAK_ADMIN_PASSWORD}" \
    -d "grant_type=password" \
    -d "client_id=admin-cli" | jq -r '.access_token')

if [ "$ADMIN_TOKEN" == "null" ] || [ -z "$ADMIN_TOKEN" ]; then
    echo "❌ Failed to get admin token"
    exit 1
fi
echo "✅ Admin token obtained"

# Check if realm already exists
REALM_EXISTS=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}" \
    -H "Authorization: Bearer ${ADMIN_TOKEN}" \
    -H "Content-Type: application/json" | jq -r '.realm // empty')

if [ -n "$REALM_EXISTS" ]; then
    echo "ℹ️  Realm '${REALM_NAME}' already exists, skipping creation"
else
    # Create realm
    echo "📝 Creating realm '${REALM_NAME}'..."
    curl -s -X POST "${KEYCLOAK_URL}/admin/realms" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "{
            \"realm\": \"${REALM_NAME}\",
            \"enabled\": true,
            \"displayName\": \"Wallet Realm\",
            \"loginWithEmailAllowed\": true,
            \"duplicateEmailsAllowed\": false,
            \"resetPasswordAllowed\": true,
            \"editUsernameAllowed\": false,
            \"bruteForceProtected\": true
        }" > /dev/null
    echo "✅ Realm created"
fi

# Create roles
echo "👥 Creating roles..."
ROLES=("admin" "checker" "maker")
for ROLE in "${ROLES[@]}"; do
    ROLE_EXISTS=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/roles/${ROLE}" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" | jq -r '.name // empty')
    
    if [ -n "$ROLE_EXISTS" ]; then
        echo "   ℹ️  Role '${ROLE}' already exists, skipping"
    else
        curl -s -X POST "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/roles" \
            -H "Authorization: Bearer ${ADMIN_TOKEN}" \
            -H "Content-Type: application/json" \
            -d "{
                \"name\": \"${ROLE}\",
                \"description\": \"${ROLE^} role for wallet service\"
            }" > /dev/null
        echo "   ✅ Role '${ROLE}' created"
    fi
done

# Check if client already exists
CLIENT_EXISTS=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients?clientId=${CLIENT_ID}" \
    -H "Authorization: Bearer ${ADMIN_TOKEN}" \
    -H "Content-Type: application/json" | jq -r '.[0].id // empty')

if [ -n "$CLIENT_EXISTS" ]; then
    echo "ℹ️  Client '${CLIENT_ID}' already exists, updating..."
    CLIENT_UUID=$CLIENT_EXISTS
    
    # Update client
    curl -s -X PUT "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients/${CLIENT_UUID}" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "{
            \"clientId\": \"${CLIENT_ID}\",
            \"enabled\": true,
            \"clientAuthenticatorType\": \"client-secret\",
            \"secret\": \"${CLIENT_SECRET}\",
            \"standardFlowEnabled\": true,
            \"directAccessGrantsEnabled\": true,
            \"serviceAccountsEnabled\": true,
            \"publicClient\": false,
            \"protocol\": \"openid-connect\",
            \"attributes\": {
                \"access.token.lifespan\": \"300\",
                \"client.secret.creation.time\": \"$(date +%s)\"
            }
        }" > /dev/null
    echo "✅ Client updated"
else
    # Create client
    echo "📝 Creating client '${CLIENT_ID}'..."
    CLIENT_RESPONSE=$(curl -s -X POST "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "{
            \"clientId\": \"${CLIENT_ID}\",
            \"enabled\": true,
            \"clientAuthenticatorType\": \"client-secret\",
            \"secret\": \"${CLIENT_SECRET}\",
            \"standardFlowEnabled\": true,
            \"directAccessGrantsEnabled\": true,
            \"serviceAccountsEnabled\": true,
            \"publicClient\": false,
            \"protocol\": \"openid-connect\",
            \"attributes\": {
                \"access.token.lifespan\": \"300\"
            }
        }")
    
    # Get client UUID from Location header or response
    CLIENT_UUID=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients?clientId=${CLIENT_ID}" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" | jq -r '.[0].id')
    echo "✅ Client created with ID: ${CLIENT_UUID}"
fi

# Get client UUID if not already set
if [ -z "$CLIENT_UUID" ]; then
    CLIENT_UUID=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients?clientId=${CLIENT_ID}" \
        -H "Authorization: Bearer ${ADMIN_TOKEN}" \
        -H "Content-Type: application/json" | jq -r '.[0].id')
fi

# Configure client scopes and mappers
echo "⚙️  Configuring client settings..."

# Get service account user ID
SERVICE_ACCOUNT_USER=$(curl -s -X GET "${KEYCLOAK_URL}/admin/realms/${REALM_NAME}/clients/${CLIENT_UUID}/service-account-user" \
    -H "Authorization: Bearer ${ADMIN_TOKEN}" \
    -H "Content-Type: application/json" | jq -r '.id')

if [ -n "$SERVICE_ACCOUNT_USER" ] && [ "$SERVICE_ACCOUNT_USER" != "null" ]; then
    echo "   ✅ Service account user found: ${SERVICE_ACCOUNT_USER}"
fi

echo ""
echo "🎉 Keycloak initialization completed successfully!"
echo ""
echo "📋 Summary:"
echo "   Realm: ${REALM_NAME}"
echo "   Client ID: ${CLIENT_ID}"
echo "   Client Secret: ${CLIENT_SECRET}"
echo "   Roles: admin, checker, maker"
echo ""
echo "🔗 Keycloak Admin Console: ${KEYCLOAK_URL}"
echo "   Username: ${KEYCLOAK_ADMIN}"
echo "   Password: ${KEYCLOAK_ADMIN_PASSWORD}"
echo ""

