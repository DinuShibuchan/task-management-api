# Task Management REST API

A Task Management REST API built with **Go** and **Gin**, organized using clean layered architecture (`Handler` → `Service` → `Repository` → `Model`).

## Project Structure

```text
.
├── cmd/
│   └── server/
│       └── main.go                                 # Application entrypoint & dependency wiring
├── internal/
│   ├── handler/
│   │   ├── task_handler.go                         # HTTP handlers & JSON/status code mapping
│   │   └── task_handler_test.go                    # HTTP endpoint integration tests
│   ├── model/
│   │   └── task.go                                 # Task entity, status enum & request/response DTOs
│   ├── repository/
│   │   ├── task_repository.go                      # Thread-safe in-memory store
│   │   └── task_repository_test.go                 # Repository unit tests
│   ├── router/
│   │   └── router.go                               # Gin router configuration
│   └── service/
│       ├── task_service.go                         # Business logic & input validation
│       └── task_service_test.go                    # Service unit tests
├── postman/
│   └── task-management-api.postman_collection.json # Postman collection for all endpoints
├── output/                                         # Terminal test & Postman output screenshots
├── go.mod
├── go.sum
└── README.md
```

## Prerequisites

- Go 1.21+ installed (`go version`)

## Running the Application

1. Install dependencies:
   ```bash
   go mod tidy
   ```
2. Start the server (defaults to port `8080`, override with `PORT` env var):
   ```bash
   go run ./cmd/server
   ```
3. Run all tests:
   ```bash
   go test -v ./...
   ```

## API Endpoints

Base URL: `http://localhost:8080`

| Method | Endpoint             | Description          | Success Status |
| ------ | -------------------- | -------------------- | -------------- |
| POST   | `/api/v1/tasks`      | Create a new task    | `201 Created`  |
| GET    | `/api/v1/tasks`      | Retrieve all tasks   | `200 OK`       |
| GET    | `/api/v1/tasks/:id`  | Retrieve task by ID  | `200 OK`       |
| PUT    | `/api/v1/tasks/:id`  | Update a task        | `200 OK`       |
| DELETE | `/api/v1/tasks/:id`  | Delete a task        | `200 OK`       |
| GET    | `/health`            | Health check         | `200 OK`       |

### Task Schema

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Design REST API",
  "description": "Implement layered Go and Gin backend",
  "status": "Pending",
  "created_at": "2026-12-08T09:45:00Z"
}
```

- `status` must be `"Pending"` (default if omitted on creation) or `"Completed"`.

### Error Responses

All errors return a consistent JSON structure:

```json
{
  "error": "task not found"
}
```

- `400 Bad Request` — Invalid JSON, missing/blank `title`, invalid `status`, or empty update payload.
- `404 Not Found` — Task ID does not exist.

## API Examples (curl)

### Create a Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Design REST API","description":"Implement layered Go and Gin backend","status":"Pending"}'
```

### Get All Tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Get Task by ID
```bash
curl http://localhost:8080/api/v1/tasks/<task-id>
```

### Update a Task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/<task-id> \
  -H "Content-Type: application/json" \
  -d '{"title":"Design REST API","description":"Completed implementation","status":"Completed"}'
```

### Delete a Task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/<task-id>
```

## Postman Collection

Import [postman/task-management-api.postman_collection.json](postman/task-management-api.postman_collection.json) into Postman to test all endpoints, including automated `taskId` chaining and error-case assertions (`400` and `404`).

## Screenshots & Test Output

Screenshots of the automated test suite (`go test -v ./...`) and Postman API verification are saved in the [output/](output/) folder:

### Terminal Test Output (`go test -v ./...`)
- Handler Tests: [output/01-go-test-handler.png](output/01-go-test-handler.png)
- Repository Tests: [output/02-go-test-repository.png](output/02-go-test-repository.png)
- Service Tests: [output/03-go-test-service.png](output/03-go-test-service.png)

### Postman API Verification
- Health Check (`GET /health` → `200 OK`): [output/04-postman-health-check.png](output/04-postman-health-check.png)
- Create Task (`POST /api/v1/tasks` → `201 Created`): [output/05-postman-create-task.png](output/05-postman-create-task.png)
- Get All Tasks (`GET /api/v1/tasks` → `200 OK`): [output/06-postman-get-all-tasks.png](output/06-postman-get-all-tasks.png)
- Get Task by ID (`GET /api/v1/tasks/:id` → `200 OK`): [output/07-postman-get-task-by-id.png](output/07-postman-get-task-by-id.png)
- Update Task (`PUT /api/v1/tasks/:id` → `200 OK`): [output/08-postman-update-task.png](output/08-postman-update-task.png)
- Delete Task (`DELETE /api/v1/tasks/:id` → `200 OK`): [output/09-postman-delete-task.png](output/09-postman-delete-task.png)
- Invalid Input (`POST /api/v1/tasks` → `400 Bad Request`): [output/10-postman-invalid-input-400.png](output/10-postman-invalid-input-400.png)
- Task Not Found (`GET /api/v1/tasks/:id` → `404 Not Found`): [output/11-postman-not-found-404.png](output/11-postman-not-found-404.png)
