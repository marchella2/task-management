package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"task-management/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MockIdempotencyRepository struct {
	mu   sync.Mutex
	data map[uuid.UUID]*model.IdempotencyKey
}

func NewMockIdempotencyRepository() *MockIdempotencyRepository {
	return &MockIdempotencyRepository{
		data: make(map[uuid.UUID]*model.IdempotencyKey),
	}
}

func (m *MockIdempotencyRepository) Save(ctx context.Context, key *model.IdempotencyKey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key.Key] = key
	return nil
}

func (m *MockIdempotencyRepository) Get(ctx context.Context, key uuid.UUID) (*model.IdempotencyKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	val, ok := m.data[key]
	if !ok {
		return nil, nil
	}
	// Return copy
	k := *val
	return &k, nil
}

func (m *MockIdempotencyRepository) InsertProcessing(ctx context.Context, key uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, exists := m.data[key]
	if exists {
		return false, nil // Conflict
	}
	m.data[key] = &model.IdempotencyKey{
		Key:       key,
		Status:    "PROCESSING",
		CreatedAt: time.Now(),
	}
	return true, nil // Inserted
}

func (m *MockIdempotencyRepository) UpdateCompleted(ctx context.Context, key uuid.UUID, status int, body []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if val, ok := m.data[key]; ok {
		val.Status = "COMPLETED"
		val.ResponseStatus = status
		val.ResponseBody = body
	}
	return nil
}

func TestIdempotency(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	mockRepo := NewMockIdempotencyRepository()

	var processCount int32

	// Dummy endpoint simulating task creation
	app.Post("/tasks", IdempotencyMiddleware(mockRepo), func(c *fiber.Ctx) error {
		// Simulate some processing delay
		time.Sleep(50 * time.Millisecond)

		atomic.AddInt32(&processCount, 1)

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Task created",
		})
	})

	idempotencyKey := uuid.New().String()

	t.Run("Sequential Requests", func(t *testing.T) {
		// First request
		req1, _ := http.NewRequest("POST", "http://localhost:3000/tasks", bytes.NewBuffer([]byte(`{}`)))
		req1.Header.Set("Idempotency-Key", idempotencyKey)
		req1.Header.Set("Content-Type", "application/json")

		resp1, err := app.Test(req1)
		if err != nil {
			t.Fatalf("app.Test error: %v", err)
		}
		if resp1.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp1.StatusCode)
		}

		// Second request with same key
		req2, _ := http.NewRequest("POST", "http://localhost:3000/tasks", bytes.NewBuffer([]byte(`{}`)))
		req2.Header.Set("Idempotency-Key", idempotencyKey)
		req2.Header.Set("Content-Type", "application/json")

		resp2, err := app.Test(req2)
		if err != nil {
			t.Fatalf("app.Test error: %v", err)
		}
		if resp2.StatusCode != fiber.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp2.StatusCode)
		}

		if resp2.Header.Get("Idempotent-Replayed") != "true" {
			t.Errorf("Expected Idempotent-Replayed header to be true")
		}

		if atomic.LoadInt32(&processCount) != 1 {
			t.Errorf("Expected handler to be processed exactly 1 time, got %d", atomic.LoadInt32(&processCount))
		}
	})

	t.Run("Concurrent Requests (Race Condition)", func(t *testing.T) {
		newKey := uuid.New().String()
		var wg sync.WaitGroup
		numRequests := 10

		processCount = 0 // Reset counter

		for i := 0; i < numRequests; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest("POST", "http://localhost:3000/tasks", bytes.NewBuffer([]byte(`{}`)))
				req.Header.Set("Idempotency-Key", newKey)
				req.Header.Set("Content-Type", "application/json")

				resp, err := app.Test(req)
				if err != nil {
					t.Errorf("app.Test error: %v", err)
					return
				}

				var body map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&body)

				// It could be 201 (if it was the first or completed)
				// or 409 Conflict (if another thread is currently processing it)
				if resp.StatusCode != fiber.StatusCreated && resp.StatusCode != fiber.StatusConflict {
					t.Errorf("Unexpected status code: %d", resp.StatusCode)
				}
			}()
		}

		wg.Wait()

		if atomic.LoadInt32(&processCount) != 1 {
			t.Errorf("Expected handler to be processed exactly 1 time in concurrent scenario, got %d", atomic.LoadInt32(&processCount))
		}
	})
}
