package main

import (
	"context"

	_ "gitlab.com/microservices3192527/wallet/docs" // Import docs for Swagger
	"gitlab.com/microservices3192527/wallet/initiator"
)

// @title           Wallet Service API
// @version         1.0
// @description     A comprehensive digital wallet backend service with user management, account handling, and transaction processing.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	// Initialize the application
	initiator.Init(context.Background())
}
