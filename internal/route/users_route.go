package route

import (
	"github.com/gofiber/fiber/v2"
	"task-management/internal/controller"
)

func AuthRoute(api fiber.Router, controller *controller.Controllers) {
	auth := api.Group("/auth")

	auth.Post("/register", controller.User.Register)
	auth.Post("/login", controller.User.Login)
	auth.Post("/forgot-password", controller.User.ForgotPassword)
	auth.Post("/reset-password", controller.User.ResetPassword)
}
