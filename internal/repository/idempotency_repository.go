package repository

import (
	"context"
	"database/sql"
	"errors"
	"task-management/internal/model"

	"github.com/google/uuid"
)

type IdempotencyRepository interface {
	Save(ctx context.Context, key *model.IdempotencyKey) error
	Get(ctx context.Context, key uuid.UUID) (*model.IdempotencyKey, error)
	InsertProcessing(ctx context.Context, key uuid.UUID) (bool, error)
	UpdateCompleted(ctx context.Context, key uuid.UUID, status int, body []byte) error
}

type idempotencyRepository struct {
	db *sql.DB
}

func NewIdempotencyRepository(db *sql.DB) IdempotencyRepository {
	return &idempotencyRepository{db: db}
}

func (r *idempotencyRepository) Save(ctx context.Context, key *model.IdempotencyKey) error {
	query := `INSERT INTO idempotency_keys 
    			(key, status, response_status, response_body, created_at) 
			  VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, key.Key, key.Status, key.ResponseStatus, key.ResponseBody, key.CreatedAt)
	return err
}

func (r *idempotencyRepository) Get(ctx context.Context, key uuid.UUID) (*model.IdempotencyKey, error) {
	query := `SELECT 
    			key, status, response_status, response_body, created_at 
			  FROM 
			      idempotency_keys 
			  WHERE key = $1`
	var k model.IdempotencyKey

	// Handle response status and response body
	var respStatus sql.NullInt64
	var respBody []byte

	err := r.db.QueryRowContext(ctx, query, key).Scan(&k.Key, &k.Status, &respStatus, &respBody, &k.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if respStatus.Valid {
		k.ResponseStatus = int(respStatus.Int64)
	}
	k.ResponseBody = respBody

	return &k, nil
}

func (r *idempotencyRepository) InsertProcessing(ctx context.Context, key uuid.UUID) (bool, error) {
	query := `INSERT INTO idempotency_keys 
    			(key, status, created_at) 
			  VALUES 
			      ($1, 'PROCESSING', NOW()) 
			  ON CONFLICT 
			  	(key) 
			  DO NOTHING RETURNING key`
	var returnedKey uuid.UUID
	err := r.db.QueryRowContext(ctx, query, key).Scan(&returnedKey)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil // Conflict, key already exists
		}
		return false, err
	}

	return true, nil
}

func (r *idempotencyRepository) UpdateCompleted(ctx context.Context, key uuid.UUID, status int, body []byte) error {
	query := `UPDATE 
    			idempotency_keys 
			  SET status = 'COMPLETED', 
			      response_status = $1, 
			      response_body = $2 
			  WHERE key = $3`
	_, err := r.db.ExecContext(ctx, query, status, body, key)
	return err
}
