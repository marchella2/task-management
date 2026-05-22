package main

import (
	"log"
	"task-management/internal/middleware"

	"task-management/internal/config"
	"task-management/internal/controller"
	"task-management/internal/repository"
	"task-management/internal/route"
	"task-management/internal/usecase"
	"task-management/pkg/database"
	"task-management/pkg/logger"

	"github.com/gofiber/fiber/v2"
	_ "task-management/docs"
)

// @title Task Management API
// @version 1.0
// @description REST API for a Task Management application.

// @host localhost:3000
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Initialize logger
	logger.SetupLogger()

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	db, err := database.ConnectPostgres(cfg.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Initialize wrappers
	repos := repository.NewRepositories(db)
	usecases := usecase.NewUsecases(repos, cfg)
	controllers := controller.NewControllers(usecases)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})

	// Setup Routes
	route.SetupRoutes(app, controllers, repos.Idempotency, cfg)

	// Start server
	log.Printf("Starting server on port %s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
