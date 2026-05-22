package middleware

import (
	"log/slog"
	"strings"
	"time"

	"task-management/pkg/errors"
	"task-management/pkg/jwt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	if e, ok := err.(*errors.APIError); ok {
		if e.Code >= 500 {
			slog.Error("Unhandled exception", slog.String("error", e.Error()), slog.String("path", c.Path()))
		} else {
			slog.Warn("Client error", slog.String("error", e.Message), slog.String("path", c.Path()))
		}
		return c.Status(e.Code).JSON(e)
	}

	if e, ok := err.(*fiber.Error); ok {
		slog.Warn("Client error", slog.String("error", e.Message), slog.String("path", c.Path()))
		return c.Status(e.Code).JSON(errors.NewAPIError(e.Code, e.Message))
	}

	slog.Error("Unhandled exception", slog.String("error", err.Error()), slog.String("path", c.Path()))
	return c.Status(fiber.StatusInternalServerError).JSON(errors.NewAPIError(fiber.StatusInternalServerError, "Internal server error"))
}

func LoggerMiddleware(c *fiber.Ctx) error {
	start := time.Now()
	requestID := uuid.New().String()
	c.Locals("request_id", requestID)

	err := c.Next()

	latency := time.Since(start).Milliseconds()
	status := c.Response().StatusCode()

	slog.Info("HTTP Request",
		slog.String("request_id", requestID),
		slog.String("method", c.Method()),
		slog.String("path", c.Path()),
		slog.Int("status_code", status),
		slog.Int64("latency_ms", latency),
	)

	return err
}

func AuthMiddleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return errors.ErrUnauthorized
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwt.ParseToken(tokenStr, secret)
		if err != nil {
			return errors.ErrUnauthorized
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("team_id", claims.TeamID)

		return c.Next()
	}
}
