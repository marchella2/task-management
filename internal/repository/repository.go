package repository

import "database/sql"

type Repositories struct {
	User        UserRepository
	Task        TaskRepository
	Idempotency IdempotencyRepository
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		User:        NewUserRepository(db),
		Task:        NewTaskRepository(db),
		Idempotency: NewIdempotencyRepository(db),
	}
}
