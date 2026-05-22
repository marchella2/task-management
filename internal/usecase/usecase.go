package usecase

import (
	"task-management/internal/config"
	"task-management/internal/repository"
	"time"
)

type Usecases struct {
	User UserUsecase
	Task TaskUsecase
}

func NewUsecases(repos *repository.Repositories, cfg *config.Config) *Usecases {
	return &Usecases{
		User: NewUserUsecase(repos.User, cfg.JWTSecret, time.Duration(cfg.ResetTokenExpiry)*time.Hour),
		Task: NewTaskUsecase(repos.Task, repos.User),
	}
}
