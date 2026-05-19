package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ebenezeramoafo/taskmanager/internal/handler"
	"github.com/ebenezeramoafo/taskmanager/internal/logger"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Task Manager API"))
}

func main() {

// Initialize logger
	logInstance := initializeLogger()


	mux := http.NewServeMux()
	projectHandler := handler.ProjectHandler{}

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /projects", projectHandler.GetAllProjects)
	mux.HandleFunc("GET /projects/{id}", projectHandler.GetProjectByID)
	mux.HandleFunc("POST /projects/create", projectHandler.CreateProject)
	mux.HandleFunc("PUT /projects/update", projectHandler.UpdateProject)
	mux.HandleFunc("DELETE /projects/delete", projectHandler.DeleteProject)

	logInstance.Info("Starting server on port :4000")

	err := http.ListenAndServe(":4000", mux)
	logInstance.Error("Failed to start server", err)
	os.Exit(1)
}

func initializeLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("task-manager.log")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	return logInstance
}
