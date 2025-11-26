# Keycloak Integration

This package provides Keycloak integration for authentication and authorization in the wallet service.

## Features

- **JWT Token Validation**: Validates JWT tokens from Keycloak using public keys from JWKS endpoint
- **Role-Based Access Control**: Middleware for checking user roles (admin, checker, maker)
- **Admin Client**: Keycloak Admin API client for user management operations
- **Automatic Key Rotation**: Public keys are automatically reloaded when needed

## Configuration

Add the following environment variables:

```env
KEYCLOAK_URL=http://localhost:8090
KEYCLOAK_REALM=wallet-realm
KEYCLOAK_CLIENT_ID=wallet-service
KEYCLOAK_CLIENT_SECRET=wallet-service-secret
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=admin123
```

## Usage

### Authentication Middleware

Apply authentication middleware to protected routes:

```go
import (
    "gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
    "gitlab.com/microservices3192527/wallet/platform/keycloak"
)

// Initialize Keycloak manager
keycloakManager, err := keycloak.NewKeycloakManager(cfg, logger)

// Apply authentication middleware
router.Use(middleware.AuthMiddleware(keycloakManager, logger))
```

### Role-Based Access Control

Require specific roles for routes:

```go
// Require admin role
router.Group(func(r chi.Router) {
    r.Use(middleware.RequireRole("admin"))
    r.Get("/admin/users", adminHandler)
})

// Require any of the specified roles
router.Group(func(r chi.Router) {
    r.Use(middleware.RequireAnyRole("checker", "maker"))
    r.Get("/transactions", transactionHandler)
})

// Require all specified roles
router.Group(func(r chi.Router) {
    r.Use(middleware.RequireAllRoles("checker", "admin"))
    r.Get("/audit", auditHandler)
})
```

### Accessing User Information

Get user information from request context:

```go
import "gitlab.com/microservices3192527/wallet/internal/handlers/middleware"

func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Get user claims
    claims, ok := middleware.GetUserClaims(ctx)
    if !ok {
        // Handle error
        return
    }
    
    // Get user ID
    userID := claims.GetUserID()
    
    // Get username
    username := claims.GetUsername()
    
    // Get email
    email := claims.GetEmail()
    
    // Check roles
    if claims.HasRole("admin") {
        // Admin logic
    }
}
```

### Admin Client

Use the admin client for user management:

```go
import "gitlab.com/microservices3192527/wallet/platform/keycloak"

// Initialize admin client
adminClient, err := keycloak.NewKeycloakAdminClient(cfg, logger)

// Create user
user := keycloak.UserRepresentation{
    Username:  "john.doe",
    Email:     "john.doe@example.com",
    FirstName: "John",
    LastName:  "Doe",
    Enabled:   true,
    Credentials: []keycloak.CredentialRepresentation{
        {
            Type:      "password",
            Value:     "password123",
            Temporary: false,
        },
    },
    RealmRoles: []string{"maker"},
}

userID, err := adminClient.CreateUser(ctx, user)

// Assign role
err = adminClient.AssignRealmRole(ctx, userID, "checker")
```

## Roles

The following roles are configured in Keycloak:

- **admin**: Full administrative access
- **checker**: Can review and approve transactions
- **maker**: Can create transactions

## Token Validation

The Keycloak manager automatically:
1. Fetches public keys from Keycloak's JWKS endpoint
2. Validates JWT token signature
3. Verifies token expiration
4. Validates issuer and audience
5. Reloads public keys when needed (for key rotation)

## Initialization

Run the Keycloak initialization script to set up the realm, client, and roles:

```bash
./scripts/keycloak-init.sh
```

Or use Docker Compose:

```bash
docker-compose -f docker-compose.dev.yml up keycloak
# Wait for Keycloak to start, then:
KEYCLOAK_URL=http://localhost:8090 ./scripts/keycloak-init.sh
```

## Testing

To test authentication:

1. Get a token from Keycloak:
```bash
curl -X POST "http://localhost:8090/realms/wallet-realm/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=your-username" \
  -d "password=your-password" \
  -d "grant_type=password" \
  -d "client_id=wallet-service" \
  -d "client_secret=wallet-service-secret"
```

2. Use the token in API requests:
```bash
curl -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  http://localhost:8080/api/v1/users
```

