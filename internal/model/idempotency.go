package model

import (
	"time"

	"github.com/google/uuid"
)

type IdempotencyKey struct {
	Key            uuid.UUID `json:"key"`
	Status         string    `json:"status"` // 'processing', 'completed'
	ResponseStatus int       `json:"response_status"`
	ResponseBody   []byte    `json:"response_body"`
	CreatedAt      time.Time `json:"created_at"`
}
