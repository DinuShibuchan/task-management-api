package service

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"task-management-api/internal/model"
	"task-management-api/internal/repository"
)

// ValidationError represents a client input validation failure.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// ErrTaskNotFound indicates the requested task does not exist.
var ErrTaskNotFound = repository.ErrTaskNotFound

// TaskService defines business operations for managing tasks.
type TaskService interface {
	CreateTask(req model.CreateTaskRequest) (*model.Task, error)
	GetAllTasks() ([]*model.Task, error)
	GetTaskByID(id string) (*model.Task, error)
	UpdateTask(id string, req model.UpdateTaskRequest) (*model.Task, error)
	DeleteTask(id string) error
}

type taskService struct {
	repo repository.TaskRepository
}

// NewTaskService creates a TaskService backed by the given repository.
func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(req model.CreateTaskRequest) (*model.Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, &ValidationError{Message: "title is required and cannot be blank"}
	}
	if len(title) > 200 {
		return nil, &ValidationError{Message: "title must not exceed 200 characters"}
	}

	status := req.Status
	if status == "" {
		status = model.StatusPending
	} else if !status.IsValid() {
		return nil, &ValidationError{Message: "status must be either 'Pending' or 'Completed'"}
	}

	task := &model.Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Status:      status,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *taskService) GetAllTasks() ([]*model.Task, error) {
	return s.repo.GetAll()
}

func (s *taskService) GetTaskByID(id string) (*model.Task, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return nil, &ValidationError{Message: "task id is required"}
	}
	return s.repo.GetByID(trimmedID)
}

func (s *taskService) UpdateTask(id string, req model.UpdateTaskRequest) (*model.Task, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return nil, &ValidationError{Message: "task id is required"}
	}

	if req.Title == nil && req.Description == nil && req.Status == nil {
		return nil, &ValidationError{Message: "at least one field (title, description, or status) must be provided"}
	}

	existing, err := s.repo.GetByID(trimmedID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, &ValidationError{Message: "title cannot be blank"}
		}
		if len(title) > 200 {
			return nil, &ValidationError{Message: "title must not exceed 200 characters"}
		}
		existing.Title = title
	}

	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}

	if req.Status != nil {
		if !req.Status.IsValid() {
			return nil, &ValidationError{Message: "status must be either 'Pending' or 'Completed'"}
		}
		existing.Status = *req.Status
	}

	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *taskService) DeleteTask(id string) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return &ValidationError{Message: "task id is required"}
	}
	return s.repo.Delete(trimmedID)
}

// IsValidationError reports whether err is a ValidationError.
func IsValidationError(err error) bool {
	var vErr *ValidationError
	return errors.As(err, &vErr)
}
