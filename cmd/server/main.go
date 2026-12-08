package main

import (
	"log"
	"os"

	"task-management-api/internal/handler"
	"task-management-api/internal/repository"
	"task-management-api/internal/router"
	"task-management-api/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	taskRepo := repository.NewInMemoryTaskRepository()
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	r := router.SetupRouter(taskHandler)

	log.Printf("Starting Task Management API server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
