package controller

import (
	"task-management/internal/model"
	"task-management/internal/usecase"
	"task-management/pkg/errors"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userUsecase usecase.UserUsecase
}

func NewUserController(userUsecase usecase.UserUsecase) *UserController {
	return &UserController{
		userUsecase: userUsecase,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.UserRegisterRequest true "User Registration Request"
// @Success 201 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /auth/register [post]
func (c *UserController) Register(ctx *fiber.Ctx) error {
	var req model.UserRegisterRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	user, err := c.userUsecase.Register(ctx.Context(), &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.NewBaseResponse(fiber.StatusCreated, "Success Register User", user))
}

// Login godoc
// @Summary Login user
// @Description Login user with email and password to get JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.UserLoginRequest true "User Login Request"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /auth/login [post]
func (c *UserController) Login(ctx *fiber.Ctx) error {
	var req model.UserLoginRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	resp, err := c.userUsecase.Login(ctx.Context(), &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse(fiber.StatusOK, "Login Success", resp))
}

// ForgotPassword godoc
// @Summary Request password reset
// @Description Send email to receive a password reset token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.ForgotPasswordRequest true "Forgot Password Request"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /auth/forgot-password [post]
func (c *UserController) ForgotPassword(ctx *fiber.Ctx) error {
	var req model.ForgotPasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	token, err := c.userUsecase.ForgotPassword(ctx.Context(), &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse(fiber.StatusOK, "Success generate reset token password", model.ForgotPasswordResponse{
		ResetToken: token,
	}))
}

// ResetPassword godoc
// @Summary Reset password with token
// @Description Reset password using the token received via email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.ResetPasswordRequest true "Reset Password Request"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /auth/reset-password [post]
func (c *UserController) ResetPassword(ctx *fiber.Ctx) error {
	var req model.ResetPasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	if err := c.userUsecase.ResetPassword(ctx.Context(), &req); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse[any](fiber.StatusOK, "Password has been reset successfully", nil))
}
