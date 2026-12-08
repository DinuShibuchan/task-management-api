package service

import (
	"errors"
	"testing"

	"task-management-api/internal/model"
	"task-management-api/internal/repository"
)

func TestTaskService_CreateAndRetrieve(t *testing.T) {
	repo := repository.NewInMemoryTaskRepository()
	svc := NewTaskService(repo)

	created, err := svc.CreateTask(model.CreateTaskRequest{
		Title:       "  Build REST API  ",
		Description: "  Use Go and Gin  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected generated ID")
	}
	if created.Title != "Build REST API" {
		t.Fatalf("expected trimmed title, got %q", created.Title)
	}
	if created.Status != model.StatusPending {
		t.Fatalf("expected default status Pending, got %s", created.Status)
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("expected non-zero CreatedAt")
	}

	fetched, err := svc.GetTaskByID(created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fetched.ID != created.ID {
		t.Fatalf("expected ID %s, got %s", created.ID, fetched.ID)
	}
}

func TestTaskService_Validation(t *testing.T) {
	repo := repository.NewInMemoryTaskRepository()
	svc := NewTaskService(repo)

	// Blank title
	if _, err := svc.CreateTask(model.CreateTaskRequest{Title: "   "}); !IsValidationError(err) {
		t.Fatalf("expected ValidationError for blank title, got %v", err)
	}

	// Invalid status
	if _, err := svc.CreateTask(model.CreateTaskRequest{Title: "Valid", Status: "InProgress"}); !IsValidationError(err) {
		t.Fatalf("expected ValidationError for invalid status, got %v", err)
	}

	created, err := svc.CreateTask(model.CreateTaskRequest{Title: "Initial"})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	// Empty update payload
	if _, err := svc.UpdateTask(created.ID, model.UpdateTaskRequest{}); !IsValidationError(err) {
		t.Fatalf("expected ValidationError for empty update, got %v", err)
	}

	// Blank title update
	blank := "  "
	if _, err := svc.UpdateTask(created.ID, model.UpdateTaskRequest{Title: &blank}); !IsValidationError(err) {
		t.Fatalf("expected ValidationError for blank title update, got %v", err)
	}

	// Invalid status update
	badStatus := model.TaskStatus("Archived")
	if _, err := svc.UpdateTask(created.ID, model.UpdateTaskRequest{Status: &badStatus}); !IsValidationError(err) {
		t.Fatalf("expected ValidationError for invalid status update, got %v", err)
	}
}

func TestTaskService_NotFound(t *testing.T) {
	repo := repository.NewInMemoryTaskRepository()
	svc := NewTaskService(repo)

	if _, err := svc.GetTaskByID("unknown"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}

	title := "Updated"
	if _, err := svc.UpdateTask("unknown", model.UpdateTaskRequest{Title: &title}); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}

	if err := svc.DeleteTask("unknown"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
}
