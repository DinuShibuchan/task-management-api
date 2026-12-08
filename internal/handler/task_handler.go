package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"task-management-api/internal/model"
	"task-management-api/internal/service"
)

// TaskHandler handles HTTP requests for task resources.
type TaskHandler struct {
	service service.TaskService
}

// NewTaskHandler creates a new TaskHandler with the given TaskService.
func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{service: svc}
}

// CreateTask handles POST /api/v1/tasks.
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req model.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid request payload: " + err.Error(),
		})
		return
	}

	task, err := h.service.CreateTask(req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetAllTasks handles GET /api/v1/tasks.
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks, err := h.service.GetAllTasks()
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTaskByID handles GET /api/v1/tasks/:id.
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.GetTaskByID(id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTask handles PUT /api/v1/tasks/:id.
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var req model.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid request payload: " + err.Error(),
		})
		return
	}

	task, err := h.service.UpdateTask(id, req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask handles DELETE /api/v1/tasks/:id.
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteTask(id); err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, model.MessageResponse{
		Message: "task deleted successfully",
	})
}

func handleError(c *gin.Context, err error) {
	switch {
	case service.IsValidationError(err):
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
	}
}
