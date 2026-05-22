package model

import "time"

type BaseResponse[T any] struct {
	Code      int       `json:"code"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Data      T         `json:"data"`
}

type SwaggerBaseResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

func NewBaseResponse[T any](code int, message string, data T) BaseResponse[T] {
	return BaseResponse[T]{
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
		Data:      data,
	}
}
