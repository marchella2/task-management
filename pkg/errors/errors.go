package errors

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

type APIError struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

func (e *APIError) Error() string {
	return e.Message
}

func NewAPIError(code int, message string) *APIError {
	return &APIError{
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
		Data:      nil,
	}
}

var (
	ErrUnauthorized = NewAPIError(fiber.StatusUnauthorized, "Invalid or missing token")
	ErrNotFound     = NewAPIError(fiber.StatusNotFound, "Resource not found")
	ErrBadRequest   = NewAPIError(fiber.StatusBadRequest, "Invalid request payload")
	ErrInternal     = NewAPIError(fiber.StatusInternalServerError, "Internal server error")
	ErrConflict     = NewAPIError(fiber.StatusConflict, "Resource conflict or concurrent modification")
)
