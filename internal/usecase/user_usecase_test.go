package usecase

import (
	"context"
	"testing"
	"time"

	"task-management/internal/model"
	"task-management/pkg/errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	GetByEmailFunc      func(ctx context.Context, email string) (*model.User, error)
	CreateFunc          func(ctx context.Context, user *model.User) error
	GetByIDFunc         func(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdatePasswordFunc  func(ctx context.Context, id uuid.UUID, passwordHash string, updatedAt time.Time) error
	CreateResetTokenFunc func(ctx context.Context, token *model.PasswordResetToken) error
	GetValidResetTokenFunc func(ctx context.Context, userID uuid.UUID) (*model.PasswordResetToken, error)
	DeleteResetTokensFunc func(ctx context.Context, userID uuid.UUID) error
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, nil
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, user)
	}
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockUserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string, updatedAt time.Time) error {
	if m.UpdatePasswordFunc != nil {
		return m.UpdatePasswordFunc(ctx, id, passwordHash, updatedAt)
	}
	return nil
}

func (m *MockUserRepository) CreateResetToken(ctx context.Context, token *model.PasswordResetToken) error {
	if m.CreateResetTokenFunc != nil {
		return m.CreateResetTokenFunc(ctx, token)
	}
	return nil
}

func (m *MockUserRepository) GetValidResetToken(ctx context.Context, userID uuid.UUID) (*model.PasswordResetToken, error) {
	if m.GetValidResetTokenFunc != nil {
		return m.GetValidResetTokenFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockUserRepository) DeleteResetTokens(ctx context.Context, userID uuid.UUID) error {
	if m.DeleteResetTokensFunc != nil {
		return m.DeleteResetTokensFunc(ctx, userID)
	}
	return nil
}

func TestUserRegister(t *testing.T) {
	t.Run("Success Register", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return nil, nil // User does not exist
			},
			CreateFunc: func(ctx context.Context, user *model.User) error {
				return nil // Success
			},
		}

		u := NewUserUsecase(mockRepo, "secret", time.Hour)
		req := &model.UserRegisterRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		user, err := u.Register(context.Background(), req)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if user == nil {
			t.Errorf("Expected user object, got nil")
		}
		if user.Email != req.Email {
			t.Errorf("Expected email %s, got %s", req.Email, user.Email)
		}
	})

	t.Run("Duplicate Email Register", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{Email: email}, nil // User already exists
			},
		}

		u := NewUserUsecase(mockRepo, "secret", time.Hour)
		req := &model.UserRegisterRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		user, err := u.Register(context.Background(), req)

		if err == nil {
			t.Errorf("Expected error, got nil")
		}
		if user != nil {
			t.Errorf("Expected nil user, got object")
		}
	})
}

func TestUserLogin(t *testing.T) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	t.Run("Success Login", func(t *testing.T) {
		mockUser := &model.User{
			ID:           uuid.New(),
			Email:        "test@example.com",
			PasswordHash: string(hashedPassword),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return mockUser, nil
			},
		}

		u := NewUserUsecase(mockRepo, "secret", time.Hour)
		req := &model.UserLoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		resp, err := u.Login(context.Background(), req)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if resp == nil || resp.Token == "" {
			t.Errorf("Expected valid login response with token")
		}
	})

	t.Run("Invalid Password", func(t *testing.T) {
		mockUser := &model.User{
			ID:           uuid.New(),
			Email:        "test@example.com",
			PasswordHash: string(hashedPassword),
		}

		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return mockUser, nil
			},
		}

		u := NewUserUsecase(mockRepo, "secret", time.Hour)
		req := &model.UserLoginRequest{
			Email:    "test@example.com",
			Password: "wrongpassword",
		}

		resp, err := u.Login(context.Background(), req)

		if err == nil {
			t.Errorf("Expected error, got nil")
		}
		if resp != nil {
			t.Errorf("Expected nil response, got object")
		}
		if apiErr, ok := err.(*errors.APIError); !ok || apiErr.Code != 401 {
			t.Errorf("Expected 401 Unauthorized API error")
		}
	})
}
