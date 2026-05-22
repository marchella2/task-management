package usecase

import (
	"context"
	"database/sql"
	"testing"

	"task-management/internal/model"
	"task-management/pkg/errors"

	"github.com/google/uuid"
)

type MockTaskRepository struct {
	CreateFunc          func(ctx context.Context, task *model.Task) error
	GetByIDFunc         func(ctx context.Context, id uuid.UUID) (*model.Task, error)
	ListFunc            func(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) ([]model.Task, int, error)
	UpdateFunc          func(ctx context.Context, task *model.Task) error
	DeleteFunc          func(ctx context.Context, id uuid.UUID) error
	BeginTxFunc         func(ctx context.Context) (*sql.Tx, error)
	UpdateWithTxFunc    func(ctx context.Context, tx *sql.Tx, task *model.Task) error
	CreateLogWithTxFunc func(ctx context.Context, tx *sql.Tx, log *model.TaskLog) error
}

func (m *MockTaskRepository) Create(ctx context.Context, task *model.Task) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, task)
	}
	return nil
}
func (m *MockTaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}
func (m *MockTaskRepository) List(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) ([]model.Task, int, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, userID, filter)
	}
	return nil, 0, nil
}
func (m *MockTaskRepository) Update(ctx context.Context, task *model.Task) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, task)
	}
	return nil
}
func (m *MockTaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}
func (m *MockTaskRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	if m.BeginTxFunc != nil {
		return m.BeginTxFunc(ctx)
	}
	return nil, nil
}
func (m *MockTaskRepository) UpdateWithTx(ctx context.Context, tx *sql.Tx, task *model.Task) error {
	if m.UpdateWithTxFunc != nil {
		return m.UpdateWithTxFunc(ctx, tx, task)
	}
	return nil
}
func (m *MockTaskRepository) CreateLogWithTx(ctx context.Context, tx *sql.Tx, log *model.TaskLog) error {
	if m.CreateLogWithTxFunc != nil {
		return m.CreateLogWithTxFunc(ctx, tx, log)
	}
	return nil
}

func TestTaskCreate(t *testing.T) {
	t.Run("Success Create Task", func(t *testing.T) {
		mockTaskRepo := &MockTaskRepository{
			CreateFunc: func(ctx context.Context, task *model.Task) error {
				return nil
			},
		}

		u := NewTaskUsecase(mockTaskRepo, nil)
		userID := uuid.New()
		req := &model.CreateTaskRequest{
			Title:       "Test Task",
			Description: "Test Description",
		}

		task, err := u.Create(context.Background(), userID, req)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if task == nil {
			t.Errorf("Expected task object, got nil")
		}
		if task.Title != req.Title {
			t.Errorf("Expected title %s, got %s", req.Title, task.Title)
		}
		if task.CreatorID != userID {
			t.Errorf("Expected creator ID %v, got %v", userID, task.CreatorID)
		}
	})
}

func TestTaskGet(t *testing.T) {
	taskID := uuid.New()
	creatorID := uuid.New()
	assigneeID := uuid.New()
	unauthorizedUserID := uuid.New()

	mockTask := &model.Task{
		ID:         taskID,
		CreatorID:  creatorID,
		AssigneeID: &assigneeID,
		Title:      "Test Task",
		Status:     "pending",
	}

	mockTaskRepo := &MockTaskRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*model.Task, error) {
			if id == taskID {
				return mockTask, nil
			}
			return nil, nil
		},
	}

	u := NewTaskUsecase(mockTaskRepo, nil)

	t.Run("Success Get as Creator", func(t *testing.T) {
		task, err := u.Get(context.Background(), creatorID, taskID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if task == nil || task.ID != taskID {
			t.Errorf("Expected task with ID %v", taskID)
		}
	})

	t.Run("Success Get as Assignee", func(t *testing.T) {
		task, err := u.Get(context.Background(), assigneeID, taskID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if task == nil || task.ID != taskID {
			t.Errorf("Expected task with ID %v", taskID)
		}
	})

	t.Run("Fail Get Unauthorized User", func(t *testing.T) {
		task, err := u.Get(context.Background(), unauthorizedUserID, taskID)
		if err == nil {
			t.Errorf("Expected error for unauthorized user")
		}
		if task != nil {
			t.Errorf("Expected nil task")
		}
		if apiErr, ok := err.(*errors.APIError); !ok || apiErr.Code != 404 {
			t.Errorf("Expected 404 Not Found error")
		}
	})

	t.Run("Fail Get Non Existent Task", func(t *testing.T) {
		task, err := u.Get(context.Background(), creatorID, uuid.New())
		if err == nil {
			t.Errorf("Expected error for non-existent task")
		}
		if task != nil {
			t.Errorf("Expected nil task")
		}
	})
}
