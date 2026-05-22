package route

import (
	"task-management/internal/config"
	"task-management/internal/controller"
	"task-management/internal/middleware"
	"task-management/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func SetupRoutes(app *fiber.App, controllers *controller.Controllers, idempRepo repository.IdempotencyRepository, cfg *config.Config) {
	// Global middlewares
	app.Use(middleware.LoggerMiddleware)

	// Cors middleware
	app.Use(middleware.CorsMiddleware(cfg))

	// Swagger documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api")

	// Auth routes
	AuthRoute(api, controllers)

	// Task routes
	TasksRoute(api, controllers, idempRepo, cfg.JWTSecret)
}
