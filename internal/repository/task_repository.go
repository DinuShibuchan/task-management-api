package repository

import (
	"errors"
	"sync"

	"task-management-api/internal/model"
)

// ErrTaskNotFound is returned when a requested task does not exist.
var ErrTaskNotFound = errors.New("task not found")

// TaskRepository defines persistence operations for tasks.
type TaskRepository interface {
	Create(task *model.Task) error
	GetAll() ([]*model.Task, error)
	GetByID(id string) (*model.Task, error)
	Update(task *model.Task) error
	Delete(id string) error
}

type inMemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*model.Task
	order []string
}

// NewInMemoryTaskRepository creates a thread-safe in-memory TaskRepository.
func NewInMemoryTaskRepository() TaskRepository {
	return &inMemoryTaskRepository{
		tasks: make(map[string]*model.Task),
		order: make([]string, 0),
	}
}

func (r *inMemoryTaskRepository) Create(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := *task
	r.tasks[task.ID] = &copied
	r.order = append(r.order, task.ID)
	return nil
}

func (r *inMemoryTaskRepository) GetAll() ([]*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*model.Task, 0, len(r.order))
	for _, id := range r.order {
		if t, ok := r.tasks[id]; ok {
			copied := *t
			result = append(result, &copied)
		}
	}
	return result, nil
}

func (r *inMemoryTaskRepository) GetByID(id string) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tasks[id]
	if !ok {
		return nil, ErrTaskNotFound
	}
	copied := *t
	return &copied, nil
}

func (r *inMemoryTaskRepository) Update(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[task.ID]; !ok {
		return ErrTaskNotFound
	}
	copied := *task
	r.tasks[task.ID] = &copied
	return nil
}

func (r *inMemoryTaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[id]; !ok {
		return ErrTaskNotFound
	}
	delete(r.tasks, id)
	for i, existingID := range r.order {
		if existingID == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
	return nil
}
