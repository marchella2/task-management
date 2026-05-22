package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"task-management/internal/model"

	"github.com/google/uuid"
)

type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error)
	List(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) ([]model.Task, int, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id uuid.UUID) error

	BeginTx(ctx context.Context) (*sql.Tx, error)
	UpdateWithTx(ctx context.Context, tx *sql.Tx, task *model.Task) error
	CreateLogWithTx(ctx context.Context, tx *sql.Tx, log *model.TaskLog) error
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *model.Task) error {
	query := `INSERT INTO tasks 
    			(id, creator_id, assignee_id, title, description, status, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(ctx, query, task.ID, task.CreatorID, task.AssigneeID, task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
	return err
}

func (r *taskRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	query := `SELECT 
    			  id, creator_id, assignee_id, title, description, status, created_at, updated_at 
			  FROM 
			      tasks 
			  WHERE id = $1`
	var t model.Task
	err := r.db.QueryRowContext(ctx, query, id).Scan(&t.ID, &t.CreatorID, &t.AssigneeID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *taskRepository) List(ctx context.Context, userID uuid.UUID, filter model.TaskFilter) ([]model.Task, int, error) {
	query := `SELECT 
    			id, creator_id, assignee_id, title, description, status, created_at, updated_at 
			  FROM 
			      tasks 
			  WHERE 
			      (creator_id = $1 OR assignee_id = $1)`
	countQuery := `SELECT 
    					COUNT(*) 
				   FROM 
				       tasks 
				   WHERE 
				       (creator_id = $1 OR assignee_id = $1)`

	args := []interface{}{userID}
	countArgs := []interface{}{userID}
	argIdx := 2

	if filter.Status != "" {
		query += fmt.Sprintf(` AND status = $%d`, argIdx)
		countQuery += fmt.Sprintf(` AND status = $%d`, argIdx)
		args = append(args, filter.Status)
		countArgs = append(countArgs, filter.Status)
		argIdx++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(` AND title ILIKE $%d`, argIdx)
		countQuery += fmt.Sprintf(` AND title ILIKE $%d`, argIdx)
		args = append(args, "%"+filter.Search+"%")
		countArgs = append(countArgs, "%"+filter.Search+"%")
		argIdx++
	}

	query += ` ORDER BY created_at DESC`

	if filter.Limit > 0 {
		query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
		args = append(args, filter.Limit, filter.Offset)
	}

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.CreatorID, &t.AssigneeID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, t)
	}
	return tasks, totalCount, nil
}

func (r *taskRepository) Update(ctx context.Context, task *model.Task) error {
	query := `UPDATE 
    			tasks 
			  SET title = $1, 
			      description = $2, 
			      status = $3, 
			      updated_at = $4 
			  WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.ID)
	return err
}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM 
           		tasks 
       		  WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *taskRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *taskRepository) UpdateWithTx(ctx context.Context, tx *sql.Tx, task *model.Task) error {
	query := `UPDATE tasks 
				SET assignee_id = $1, 
				    status = $2, 
				    updated_at = $3 
				WHERE id = $4`
	_, err := tx.ExecContext(ctx, query, task.AssigneeID, task.Status, task.UpdatedAt, task.ID)
	return err
}

func (r *taskRepository) CreateLogWithTx(ctx context.Context, tx *sql.Tx, log *model.TaskLog) error {
	query := `INSERT INTO task_logs 
    			  (id, task_id, assigned_to, assigned_by, action, details, created_at) 
			  VALUES 
			      ($1, $2, $3, $4, $5, $6, $7)`
	_, err := tx.ExecContext(ctx, query, log.ID, log.TaskID, log.AssignedTo, log.AssignedBy, log.Action, log.Details, log.CreatedAt)
	return err
}
