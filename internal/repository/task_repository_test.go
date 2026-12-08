package repository

import (
	"errors"
	"testing"
	"time"

	"task-management-api/internal/model"
)

func TestInMemoryTaskRepository_CRUD(t *testing.T) {
	repo := NewInMemoryTaskRepository()

	// Empty initially
	tasks, err := repo.GetAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks, got %d", len(tasks))
	}

	// Create
	now := time.Now().UTC()
	task := &model.Task{
		ID:          "task-1",
		Title:       "Write tests",
		Description: "Add unit tests for repository",
		Status:      model.StatusPending,
		CreatedAt:   now,
	}
	if err := repo.Create(task); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// GetByID
	got, err := repo.GetByID("task-1")
	if err != nil {
		t.Fatalf("get by id failed: %v", err)
	}
	if got.Title != "Write tests" || got.Status != model.StatusPending {
		t.Fatalf("unexpected task: %+v", got)
	}

	// Update
	got.Status = model.StatusCompleted
	if err := repo.Update(got); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	updated, err := repo.GetByID("task-1")
	if err != nil {
		t.Fatalf("get after update failed: %v", err)
	}
	if updated.Status != model.StatusCompleted {
		t.Fatalf("expected Completed, got %s", updated.Status)
	}

	// Delete
	if err := repo.Delete("task-1"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := repo.GetByID("task-1"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestInMemoryTaskRepository_NotFound(t *testing.T) {
	repo := NewInMemoryTaskRepository()

	if _, err := repo.GetByID("missing"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound on GetByID, got %v", err)
	}
	if err := repo.Update(&model.Task{ID: "missing"}); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound on Update, got %v", err)
	}
	if err := repo.Delete("missing"); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound on Delete, got %v", err)
	}
}
