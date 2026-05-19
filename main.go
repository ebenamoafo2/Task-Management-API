package main

import (
	"log"
	"net/http"

	"github.com/ebenezeramoafo/taskmanager/internal/handler"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Task Manager API"))
}

func main() {
	mux := http.NewServeMux()
	projectHandler := handler.NewProjectHandler()

	mux.HandleFunc("/{$}", homeHandler)
	mux.HandleFunc("/projects", projectHandler.GetProjects)
	mux.HandleFunc("/projects/{id}", projectHandler.GetProjectByID)
	mux.HandleFunc("/projects/create", projectHandler.CreateProject)
	mux.HandleFunc("/projects/update", projectHandler.UpdateProject)
	mux.HandleFunc("/projects/delete", projectHandler.DeleteProject)

	log.Print("Starting server on port :4000")

	err := http.ListenAndServe(":4000", mux)
	if err != nil {
		log.Fatal(err)
	}
}
