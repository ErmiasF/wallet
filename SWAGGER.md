# Swagger API Documentation

This document describes how to use and maintain the Swagger API documentation for the Wallet Service.

## Overview

The Wallet Service uses [Swagger/OpenAPI](https://swagger.io/) for API documentation. The documentation is automatically generated from code annotations and can be viewed in an interactive web interface.

## Accessing the Documentation

Once the application is running, you can access the Swagger documentation at:

- **Local Development**: http://localhost:8080/swagger/index.html
- **Production**: https://your-domain.com/swagger/index.html

## Available Endpoints

### Health Endpoints
- `GET /api/v1/health` - Basic health check
- `GET /api/v1/health/database` - Database health check
- `GET /api/v1/health/kafka` - Kafka health check
- `GET /api/v1/health/vault` - Vault health check
- `GET /api/v1/health/comprehensive` - Comprehensive health check

### User Endpoints
- `POST /api/v1/users` - Create a new user
- `GET /api/v1/users/{userID}` - Get user by ID
- `PUT /api/v1/users/{userID}` - Update user
- `DELETE /api/v1/users/{userID}` - Delete user
- `GET /api/v1/users` - List users with pagination and filtering

## Generating Documentation

### Automatic Generation
The Swagger documentation is automatically generated when you run:

```bash
make swagger-generate
```

### Manual Generation
You can also generate the documentation manually:

```bash
swag init -g cmd/main.go -o docs
```

## Adding New Endpoints

To add Swagger documentation for new endpoints:

1. **Add Swagger annotations** to your handler methods:

```go
// CreateUser creates a new user
// @Summary      Create a new user
// @Description  Create a new user with the provided information
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user body CreateUserRequest true "User information"
// @Success      201 {object} middleware.SuccessResponse{data=UserResponse} "User created successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users [post]
func (u *UserHandler) CreateUser(w http.ResponseWriter, req *http.Request) {
    // Handler implementation
}
```

2. **Define request/response models** with proper annotations:

```go
// CreateUserRequest represents the request payload for creating a user
// @Description Request payload for creating a new user
type CreateUserRequest struct {
    FirstName string `json:"first_name" validate:"required,min=2,max=50" example:"John"`
    LastName  string `json:"last_name" validate:"required,min=2,max=50" example:"Doe"`
    Email     string `json:"email" validate:"required,email" example:"john.doe@example.com"`
}
```

3. **Regenerate the documentation**:

```bash
make swagger-generate
```

## Swagger Annotation Reference

### Basic Annotations
- `@Summary` - Short description of the endpoint
- `@Description` - Detailed description of the endpoint
- `@Tags` - Group endpoints by tags
- `@Accept` - Content types the endpoint accepts
- `@Produce` - Content types the endpoint produces
- `@Router` - Route path and HTTP method

### Parameter Annotations
- `@Param` - Define request parameters (path, query, body, header)
- `@Success` - Define successful response
- `@Failure` - Define error responses

### Model Annotations
- `@Description` - Describe the model
- `@example` - Provide example values for fields

## File Structure

```
docs/
├── docs.go          # Generated Swagger configuration
├── swagger.json     # OpenAPI specification in JSON format
└── swagger.yaml     # OpenAPI specification in YAML format
```

## Dependencies

The Swagger documentation uses the following packages:

- `github.com/swaggo/swag` - Swagger code generation
- `github.com/swaggo/http-swagger` - HTTP handler for serving Swagger UI
- `github.com/swaggo/gin-swagger` - Gin integration (for future use)

## Troubleshooting

### Common Issues

1. **Documentation not updating**: Make sure to regenerate after making changes:
   ```bash
   make swagger-generate
   ```

2. **Missing type definitions**: Ensure all referenced types are properly imported and annotated.

3. **Vendoring issues**: If you encounter vendoring errors, run:
   ```bash
   go mod vendor
   ```

### Validation

You can validate your Swagger specification using online tools:
- [Swagger Editor](https://editor.swagger.io/)
- [OpenAPI Validator](https://apitools.dev/swagger-parser/)

## Best Practices

1. **Keep annotations up to date** when modifying endpoints
2. **Use descriptive summaries and descriptions**
3. **Provide example values** for request/response fields
4. **Group related endpoints** using tags
5. **Document all possible response codes**
6. **Use consistent naming conventions**

## Integration with CI/CD

Consider adding Swagger generation to your CI/CD pipeline:

```yaml
# Example GitHub Actions step
- name: Generate Swagger Documentation
  run: |
    go install github.com/swaggo/swag/cmd/swag@latest
    swag init -g cmd/main.go -o docs
```

This ensures that the documentation is always up to date with the latest code changes.


