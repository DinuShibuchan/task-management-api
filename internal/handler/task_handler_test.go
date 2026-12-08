package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"task-management-api/internal/handler"
	"task-management-api/internal/model"
	"task-management-api/internal/repository"
	"task-management-api/internal/router"
	"task-management-api/internal/service"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	repo := repository.NewInMemoryTaskRepository()
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc)
	return router.SetupRouter(h)
}

func TestTaskEndpoints_FullLifecycle(t *testing.T) {
	r := setupTestRouter()

	// 1. GET /api/v1/tasks when empty -> 200 []
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var emptyList []model.Task
	if err := json.Unmarshal(w.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("failed to unmarshal list: %v", err)
	}
	if len(emptyList) != 0 {
		t.Fatalf("expected 0 tasks, got %d", len(emptyList))
	}

	// 2. POST /api/v1/tasks -> 201 Created
	createBody := `{"title":"Complete assessment","description":"Implement Go Gin Task API"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created model.Task
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to unmarshal created task: %v", err)
	}
	if created.ID == "" || created.Status != model.StatusPending {
		t.Fatalf("unexpected created task: %+v", created)
	}

	// 3. GET /api/v1/tasks/:id -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// 4. PUT /api/v1/tasks/:id -> 200 OK
	updateBody := `{"title":"Complete assessment","description":"Updated description","status":"Completed"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/tasks/"+created.ID, bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var updated model.Task
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatalf("failed to unmarshal updated task: %v", err)
	}
	if updated.Status != model.StatusCompleted || updated.Description != "Updated description" {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	// 5. DELETE /api/v1/tasks/:id -> 200 OK
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// 6. GET deleted task -> 404 Not Found
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+created.ID, nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestTaskEndpoints_ErrorCases(t *testing.T) {
	r := setupTestRouter()

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "create missing title",
			method:     http.MethodPost,
			path:       "/api/v1/tasks",
			body:       `{"description":"no title"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "create invalid status",
			method:     http.MethodPost,
			path:       "/api/v1/tasks",
			body:       `{"title":"Task","status":"Done"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "create malformed json",
			method:     http.MethodPost,
			path:       "/api/v1/tasks",
			body:       `{"title":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "get nonexistent task",
			method:     http.MethodGet,
			path:       "/api/v1/tasks/nonexistent-id",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "update nonexistent task",
			method:     http.MethodPut,
			path:       "/api/v1/tasks/nonexistent-id",
			body:       `{"title":"Updated"}`,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "delete nonexistent task",
			method:     http.MethodDelete,
			path:       "/api/v1/tasks/nonexistent-id",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = &bytes.Buffer{}
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}
