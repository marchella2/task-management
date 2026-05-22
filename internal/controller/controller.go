package controller

import "task-management/internal/usecase"

type Controllers struct {
	User *UserController
	Task *TaskController
}

func NewControllers(usecases *usecase.Usecases) *Controllers {
	return &Controllers{
		User: NewUserController(usecases.User),
		Task: NewTaskController(usecases.Task),
	}
}
