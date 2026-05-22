package usecase

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"log/slog"
	"time"

	"task-management/internal/model"
	"task-management/internal/repository"
	"task-management/pkg/errors"

	"github.com/google/uuid"
)

type TaskUsecase interface {
	Create(ctx context.Context, userID uuid.UUID, req *model.CreateTaskRequest) (*model.Task, error)
	Get(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) (*model.Task, error)
	List(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) (*model.PaginatedTasks, error)
	Update(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, req *model.UpdateTaskRequest) (*model.Task, error)
	Delete(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) error
	Assign(ctx context.Context, assignerID uuid.UUID, taskID uuid.UUID, req *model.AssignTaskRequest) error
}

type taskUsecase struct {
	taskRepo repository.TaskRepository
	userRepo repository.UserRepository
}

func NewTaskUsecase(taskRepo repository.TaskRepository, userRepo repository.UserRepository) TaskUsecase {
	return &taskUsecase{
		taskRepo: taskRepo,
		userRepo: userRepo,
	}
}

func (u *taskUsecase) Create(ctx context.Context, userID uuid.UUID, req *model.CreateTaskRequest) (*model.Task, error) {
	task := &model.Task{
		ID:          uuid.New(),
		CreatorID:   userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.taskRepo.Create(ctx, task); err != nil {
		return nil, errors.ErrInternal
	}

	return task, nil
}

func (u *taskUsecase) Get(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) (*model.Task, error) {
	task, err := u.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, errors.ErrInternal
	}
	if task == nil {
		return nil, errors.ErrNotFound
	}

	if task.CreatorID != userID && (task.AssigneeID == nil || *task.AssigneeID != userID) {
		return nil, errors.ErrNotFound // Ensure users only see tasks they own or are assigned to
	}

	return task, nil
}

func (u *taskUsecase) List(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) (*model.PaginatedTasks, error) {
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	tasks, totalCount, err := u.taskRepo.List(ctx, userID, filter)
	if err != nil {
		return nil, errors.ErrInternal
	}

	if tasks == nil {
		tasks = []model.Task{} // Return empty array instead of null
	}

	return &model.PaginatedTasks{
		Data:       tasks,
		TotalCount: totalCount,
		Page:       (filter.Offset / filter.Limit) + 1,
		Limit:      filter.Limit,
	}, nil
}

func (u *taskUsecase) Update(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, req *model.UpdateTaskRequest) (*model.Task, error) {
	task, err := u.Get(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	task.Title = req.Title
	task.Description = req.Description
	if req.Status != "" {
		task.Status = req.Status
	}
	task.UpdatedAt = time.Now()

	if err := u.taskRepo.Update(ctx, task); err != nil {
		return nil, errors.ErrInternal
	}

	return task, nil
}

func (u *taskUsecase) Delete(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) error {
	task, err := u.Get(ctx, userID, taskID)
	if err != nil {
		return err
	}

	// Only creator can delete
	if task.CreatorID != userID {
		return errors.NewAPIError(fiber.StatusForbidden, "Only creator can delete this task")
	}

	if err := u.taskRepo.Delete(ctx, taskID); err != nil {
		return errors.ErrInternal
	}

	return nil
}

func (u *taskUsecase) Assign(ctx context.Context, assignerID uuid.UUID, taskID uuid.UUID, req *model.AssignTaskRequest) error {
	assigner, err := u.userRepo.GetByID(ctx, assignerID)
	if err != nil || assigner == nil {
		return errors.ErrUnauthorized
	}

	task, err := u.Get(ctx, assignerID, taskID)
	if err != nil {
		return err
	}

	assigneeUUID, err := uuid.Parse(req.AssigneeID)
	if err != nil {
		return errors.ErrBadRequest
	}

	assignee, err := u.userRepo.GetByID(ctx, assigneeUUID)
	if err != nil || assignee == nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Assignee not found")
	}

	if assigner.TeamID == nil || assignee.TeamID == nil || *assigner.TeamID != *assignee.TeamID {
		return errors.NewAPIError(fiber.StatusBadRequest, "Users must be in the same team to assign tasks")
	}

	tx, err := u.taskRepo.BeginTx(ctx)
	if err != nil {
		return errors.ErrInternal
	}
	defer tx.Rollback()

	task.AssigneeID = &assigneeUUID
	task.UpdatedAt = time.Now()

	if err := u.taskRepo.UpdateWithTx(ctx, tx, task); err != nil {
		return errors.ErrInternal
	}

	logEntry := &model.TaskLog{
		ID:         uuid.New(),
		TaskID:     task.ID,
		AssignedTo: &assigneeUUID,
		AssignedBy: &assignerID,
		Action:     "assigned",
		Details:    "Task assigned to " + assignee.Email,
		CreatedAt:  time.Now(),
	}

	if err := u.taskRepo.CreateLogWithTx(ctx, tx, logEntry); err != nil {
		return errors.ErrInternal
	}

	if err := tx.Commit(); err != nil {
		return errors.ErrInternal
	}

	// Send notification (mock/log)
	slog.Info("Notification sent",
		slog.String("to", assignee.Email),
		slog.String("message", "You have been assigned a new task: "+task.Title))

	return nil
}
