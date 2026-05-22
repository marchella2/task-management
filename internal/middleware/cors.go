package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"task-management/internal/config"
)

func CorsMiddleware(cfg *config.Config) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     cfg.CorsAllowOrigins,
		AllowHeaders:     cfg.CorsAllowHeaders,
		AllowMethods:     cfg.CorsAllowMethods,
		AllowCredentials: cfg.CorsAllowCredentials,
	})
}
