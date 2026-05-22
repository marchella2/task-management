package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/gofiber/fiber/v2"
	"net/mail"
	"time"

	"task-management/internal/model"
	"task-management/internal/repository"
	"task-management/pkg/errors"
	"task-management/pkg/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Register(ctx context.Context, req *model.UserRegisterRequest) (*model.User, error)
	Login(ctx context.Context, req *model.UserLoginRequest) (*model.UserLoginResponse, error)
	ForgotPassword(ctx context.Context, req *model.ForgotPasswordRequest) (string, error)
	ResetPassword(ctx context.Context, req *model.ResetPasswordRequest) error
}

type userUsecase struct {
	userRepo    repository.UserRepository
	jwtSecret   string
	tokenExpiry time.Duration
}

func NewUserUsecase(userRepo repository.UserRepository, jwtSecret string, tokenExpiry time.Duration) UserUsecase {
	return &userUsecase{
		userRepo:    userRepo,
		jwtSecret:   jwtSecret,
		tokenExpiry: tokenExpiry,
	}
}

func generateResetToken() (string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw := hex.EncodeToString(b)
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return "", "", err
	}
	return raw, string(hash), nil
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (u *userUsecase) Register(ctx context.Context, req *model.UserRegisterRequest) (*model.User, error) {
	if req.Email == "" || req.Password == "" {
		return nil, errors.NewAPIError(fiber.StatusBadRequest, "Email and password are required")
	}
	if !isValidEmail(req.Email) {
		return nil, errors.NewAPIError(fiber.StatusBadRequest, "Invalid email format")
	}

	existingUser, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.ErrInternal
	}
	if existingUser != nil {
		return nil, errors.NewAPIError(fiber.StatusBadRequest, "Email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.ErrInternal
	}

	var teamID *uuid.UUID
	if req.TeamID != nil && *req.TeamID != "" {
		parsed, err := uuid.Parse(*req.TeamID)
		if err == nil {
			teamID = &parsed
		}
	}

	now := time.Now()
	user := &model.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		TeamID:       teamID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, errors.ErrInternal
	}

	return user, nil
}

func (u *userUsecase) Login(ctx context.Context, req *model.UserLoginRequest) (*model.UserLoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, errors.NewAPIError(fiber.StatusBadRequest, "Email and password are required")
	}
	if !isValidEmail(req.Email) {
		return nil, errors.NewAPIError(fiber.StatusBadRequest, "Invalid email format")
	}

	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.ErrInternal
	}
	if user == nil {
		return nil, errors.NewAPIError(fiber.StatusUnauthorized, "Invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.NewAPIError(fiber.StatusUnauthorized, "Invalid email or password")
	}

	token, err := jwt.GenerateToken(user.ID, user.TeamID, u.jwtSecret)
	if err != nil {
		return nil, errors.ErrInternal
	}

	return &model.UserLoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (u *userUsecase) ForgotPassword(ctx context.Context, req *model.ForgotPasswordRequest) (string, error) {
	if !isValidEmail(req.Email) {
		return "", errors.NewAPIError(fiber.StatusBadRequest, "Invalid email format")
	}

	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", errors.ErrInternal
	}
	if user == nil {
		return "", errors.NewAPIError(fiber.StatusNotFound, "Email not found")
	}

	rawToken, hashedToken, err := generateResetToken()
	if err != nil {
		return "", errors.ErrInternal
	}

	if err := u.userRepo.DeleteResetTokens(ctx, user.ID); err != nil {
		return "", errors.ErrInternal
	}

	now := time.Now()
	resetToken := &model.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashedToken,
		ExpiresAt: now.Add(u.tokenExpiry),
		Used:      false,
		CreatedAt: now,
	}

	if err := u.userRepo.CreateResetToken(ctx, resetToken); err != nil {
		return "", errors.ErrInternal
	}

	return rawToken, nil
}

func (u *userUsecase) ResetPassword(ctx context.Context, req *model.ResetPasswordRequest) error {
	if !isValidEmail(req.Email) {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid email format")
	}
	if req.Token == "" || req.NewPassword == "" {
		return errors.NewAPIError(fiber.StatusBadRequest, "Token and new password are required")
	}

	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return errors.ErrInternal
	}
	if user == nil {
		return errors.NewAPIError(fiber.StatusNotFound, "Email not found")
	}

	storedToken, err := u.userRepo.GetValidResetToken(ctx, user.ID)
	if err != nil {
		return errors.ErrInternal
	}
	if storedToken == nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid or expired reset token")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedToken.TokenHash), []byte(req.Token)); err != nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid reset token")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.ErrInternal
	}

	user.PasswordHash = string(hashedPassword)
	user.UpdatedAt = time.Now()

	if err := u.userRepo.UpdatePassword(ctx, user.ID, string(hashedPassword), time.Now()); err != nil {
		return errors.ErrInternal
	}

	if err := u.userRepo.DeleteResetTokens(ctx, user.ID); err != nil {
		return errors.ErrInternal
	}

	return nil
}
