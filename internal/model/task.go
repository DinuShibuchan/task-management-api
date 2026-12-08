package model

import "time"

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	StatusPending   TaskStatus = "Pending"
	StatusCompleted TaskStatus = "Completed"
)

// IsValid reports whether s is a supported task status.
func (s TaskStatus) IsValid() bool {
	return s == StatusPending || s == StatusCompleted
}

// Task represents a task entity in the system.
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

// CreateTaskRequest represents the JSON payload for creating a task.
type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
}

// UpdateTaskRequest represents the JSON payload for updating a task.
type UpdateTaskRequest struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Status      *TaskStatus `json:"status"`
}

// ErrorResponse represents a consistent API error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// MessageResponse represents a simple status message payload.
type MessageResponse struct {
	Message string `json:"message"`
}
