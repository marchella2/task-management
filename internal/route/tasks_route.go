package route

import (
	"github.com/gofiber/fiber/v2"
	"task-management/internal/controller"
	"task-management/internal/middleware"
	"task-management/internal/repository"
)

func TasksRoute(api fiber.Router, controller *controller.Controllers, idempRepo repository.IdempotencyRepository, jwtSecret string) {
	tasks := api.Group("/tasks")

	// Auth middleware
	tasks.Use(middleware.AuthMiddleware(jwtSecret))

	// Idempotent POST /tasks
	tasks.Post("/", middleware.IdempotencyMiddleware(idempRepo), controller.Task.Create)

	tasks.Get("/", controller.Task.List)
	tasks.Get("/:id", controller.Task.Get)
	tasks.Put("/:id", controller.Task.Update)
	tasks.Delete("/:id", controller.Task.Delete)

	// Assign task with transaction
	tasks.Post("/:id/assign", controller.Task.Assign)
}
