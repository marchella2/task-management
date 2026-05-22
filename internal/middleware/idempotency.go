package middleware

import (
	"task-management/internal/repository"
	"task-management/pkg/errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func IdempotencyMiddleware(idempRepo repository.IdempotencyRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		keyStr := c.Get("Idempotency-Key")
		if keyStr == "" {
			return errors.NewAPIError(fiber.StatusBadRequest, "Idempotency-Key is required")
		}

		key, err := uuid.Parse(keyStr)
		if err != nil {
			return errors.NewAPIError(fiber.StatusBadRequest, "Invalid Idempotency-Key format")
		}

		// Insert processing state
		inserted, err := idempRepo.InsertProcessing(c.Context(), key)
		if err != nil {
			return errors.ErrInternal
		}

		if !inserted {
			// Key exists, get record
			record, err := idempRepo.Get(c.Context(), key)
			if err != nil {
				return errors.ErrInternal
			}
			if record == nil {
				return errors.ErrInternal
			}

			if record.Status == "COMPLETED" {
				c.Set("Idempotent-Replayed", "true")
				c.Status(record.ResponseStatus)
				return c.Send(record.ResponseBody)
			}

			// Still processing
			return errors.ErrConflict
		}

		// Process next request
		err = c.Next()

		// Capture response status and body
		status := c.Response().StatusCode()
		body := c.Response().Body()

		// Save all response (Success / Error Client / Error Server)
		if updateErr := idempRepo.UpdateCompleted(c.Context(), key, status, body); updateErr != nil {
			// Log error (don't fail the response)
			return err
		}

		return err
	}
}
