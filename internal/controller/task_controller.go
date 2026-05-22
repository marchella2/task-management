package controller

import (
	"task-management/internal/model"
	"task-management/internal/usecase"
	"task-management/pkg/errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const msgTaskCreated = "Task created successfully"
const msgTaskFetched = "Task fetched successfully"
const msgTaskUpdated = "Task updated successfully"
const msgTaskDeleted = "Task deleted successfully"
const msgTaskAssigned = "Task assigned successfully"
const msgTasksFetched = "Tasks fetched successfully"

type TaskController struct {
	taskUsecase usecase.TaskUsecase
}

func NewTaskController(taskUsecase usecase.TaskUsecase) *TaskController {
	return &TaskController{
		taskUsecase: taskUsecase,
	}
}

func (c *TaskController) getUserID(ctx *fiber.Ctx) (uuid.UUID, error) {
	userIDStr := ctx.Locals("user_id")
	if userIDStr == nil {
		return uuid.Nil, errors.ErrUnauthorized
	}
	userID, ok := userIDStr.(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.ErrUnauthorized
	}
	return userID, nil
}

// Create godoc
// @Summary Create a new task
// @Description Create a new task. Supports idempotency via Idempotency-Key header.
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Idempotency-Key header string false "Idempotency Key (UUID)"
// @Param request body model.CreateTaskRequest true "Create Task Request"
// @Success 201 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 409 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks [post]
func (c *TaskController) Create(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	var req model.CreateTaskRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	if req.Title == "" {
		return errors.NewAPIError(fiber.StatusBadRequest, "Title is required")
	}

	task, err := c.taskUsecase.Create(ctx.Context(), userID, &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.NewBaseResponse(fiber.StatusCreated, msgTaskCreated, task))
}

// List godoc
// @Summary List tasks
// @Description List tasks for the authenticated user (either created by or assigned to them)
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status (e.g., PENDING, COMPLETED)"
// @Param search query string false "Search by title"
// @Param limit query int false "Limit number of results (default 10)"
// @Param page query int false "Page number (default 1)"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 401 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks [get]
func (c *TaskController) List(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	filter := model.TaskFilter{
		Status: ctx.Query("status"),
		Search: ctx.Query("search"),
		Limit:  ctx.QueryInt("limit", 10),
		Offset: ctx.QueryInt("offset", 0),
	}

	page := ctx.QueryInt("page", 0)
	if page > 0 {
		filter.Offset = (page - 1) * filter.Limit
	}

	tasks, err := c.taskUsecase.List(ctx.Context(), userID, filter)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse(fiber.StatusOK, msgTasksFetched, tasks))
}

// Get godoc
// @Summary Get a task by ID
// @Description Get details of a specific task by its ID
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID (UUID)"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks/{id} [get]
func (c *TaskController) Get(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	taskIDStr := ctx.Params("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid task ID format")
	}

	task, err := c.taskUsecase.Get(ctx.Context(), userID, taskID)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse(fiber.StatusOK, msgTaskFetched, task))
}

// Update godoc
// @Summary Update a task
// @Description Update the title, description, or status of a task
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID (UUID)"
// @Param request body model.UpdateTaskRequest true "Update Task Request"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks/{id} [put]
func (c *TaskController) Update(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	taskIDStr := ctx.Params("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid task ID format")
	}

	var req model.UpdateTaskRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	task, err := c.taskUsecase.Update(ctx.Context(), userID, taskID, &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse(fiber.StatusOK, msgTaskUpdated, task))
}

// Delete godoc
// @Summary Delete a task
// @Description Delete a task by its ID (only allowed for the creator)
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID (UUID)"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 403 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks/{id} [delete]
func (c *TaskController) Delete(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	taskIDStr := ctx.Params("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid task ID format")
	}

	if err := c.taskUsecase.Delete(ctx.Context(), userID, taskID); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse[any](fiber.StatusOK, msgTaskDeleted, nil))
}

// Assign godoc
// @Summary Assign a task
// @Description Assign a task to another user within the same team
// @Tags Tasks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Task ID (UUID)"
// @Param request body model.AssignTaskRequest true "Assign Task Request"
// @Success 200 {object} model.SwaggerBaseResponse
// @Failure 400 {object} errors.APIError
// @Failure 401 {object} errors.APIError
// @Failure 403 {object} errors.APIError
// @Failure 404 {object} errors.APIError
// @Failure 500 {object} errors.APIError
// @Router /tasks/{id}/assign [post]
func (c *TaskController) Assign(ctx *fiber.Ctx) error {
	userID, err := c.getUserID(ctx)
	if err != nil {
		return err
	}

	taskIDStr := ctx.Params("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return errors.NewAPIError(fiber.StatusBadRequest, "Invalid task ID format")
	}

	var req model.AssignTaskRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errors.ErrBadRequest
	}

	if req.AssigneeID == "" {
		return errors.NewAPIError(fiber.StatusBadRequest, "Assignee ID is required")
	}

	if err := c.taskUsecase.Assign(ctx.Context(), userID, taskID, &req); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.NewBaseResponse[any](fiber.StatusOK, msgTaskAssigned, nil))
}
