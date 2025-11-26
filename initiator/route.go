package initiator

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"gitlab.com/microservices3192527/wallet/internal/glue/routing"
	customMiddleware "gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	"gitlab.com/microservices3192527/wallet/platform/keycloak"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

func InitializeRoutes(router *chi.Mux, handler *HandlerLayer, keycloakManager *keycloak.KeycloakManager, logger logger.Logger) {
	router.Use(customMiddleware.CORS())
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(customMiddleware.ChiLogger(logger))
	router.Use(customMiddleware.HandlePanic(logger))
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	// Swagger documentation endpoints
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	// Redirect /swagger to /swagger/index.html for easier access
	router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
	})

	// Serve swagger.json directly for debugging
	router.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "docs/swagger.json")
	})
	apiRouter := chi.NewRouter()

	apiRouter.Group(func(publicRouter chi.Router) {
		// Basic health check
		publicRouter.Get("/health", handler.healthHandler.HealthCheck)

		// Individual dependency health checks
		publicRouter.Get("/health/database", handler.healthHandler.DatabaseHealthCheck)
		publicRouter.Get("/health/kafka", handler.healthHandler.KafkaHealthCheck)
		publicRouter.Get("/health/vault", handler.healthHandler.VaultHealthCheck)

		// Comprehensive health check
		publicRouter.Get("/health/comprehensive", handler.healthHandler.ComprehensiveHealthCheck)

		// User routes - accessible without authentication (temporarily)
		routing.InitializeUserRoutes(publicRouter, handler.userHandler, logger)
	})

	apiRouter.Group(func(protectedRouter chi.Router) {
		// Apply authentication middleware to all protected routes
		protectedRouter.Use(customMiddleware.AuthMiddleware(keycloakManager, logger))
		
		// Admin routes - require admin role
		protectedRouter.Group(func(adminRouter chi.Router) {
			adminRouter.Use(customMiddleware.RequireRole("admin"))
			// Add admin-specific routes here
		})
		
		// Checker routes - require checker role
		protectedRouter.Group(func(checkerRouter chi.Router) {
			checkerRouter.Use(customMiddleware.RequireRole("checker"))
			// Add checker-specific routes here
		})
		
		// Maker routes - require maker role
		protectedRouter.Group(func(makerRouter chi.Router) {
			makerRouter.Use(customMiddleware.RequireRole("maker"))
			// Add maker-specific routes here
		})
	})

	router.Mount("/api/v1", apiRouter)

}
