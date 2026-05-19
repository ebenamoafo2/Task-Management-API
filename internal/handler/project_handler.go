package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ebenezeramoafo/taskmanager/internal/models"
)

/*
------ProjectHandler is responsible for handling all project related operations such as creating a project, updating a project, deleting a project, and getting a project.

	GetAllProjects: Get all projects for a user
	GetProjectByID: Get a project by ID
	CreateProject: Create a new project
	UpdateProject: Update a project
	DeleteProject: Delete a project
*/
type ProjectHandler struct{}



func (ph *ProjectHandler) GetAllProjects(w http.ResponseWriter, r *http.Request) {
	projects := []models.Project{
		{ID: 1, Name: "Project 1", Description: "Description for project 1", UserID: 1, Tasks: []models.Task{
			{ID: 1, Title: "Task 1", Description: "Description for task 1", Priority: "low", UserID: 1},
			{ID: 2, Title: "Task 2", Description: "Description for task 2", Priority: "medium", UserID: 1},
		}},
		{ID: 2, Name: "Project 2", Description: "Description for project 2", UserID: 2, Tasks: []models.Task{
			{ID: 3, Title: "Task 3", Description: "Description for task 3", Priority: "high", UserID: 2},
			{ID: 4, Title: "Task 4", Description: "Description for task 4", Priority: "high", UserID: 2},
		}},
		{ID: 3, Name: "Project 3", Description: "Description for project 3", UserID: 3},
		{ID: 4, Name: "Project 4", Description: "Description for project 4", UserID: 4},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(projects); err != nil {
		//TODO: will use my own logger later
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (ph *ProjectHandler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get a project by ID"))
}

func (ph *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a new project"))

	var project models.Project
	
	//Decode the request body into the project struct
	if err := json.NewDecoder(r.Body).Decode(&project); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	//store the project in the database (not implemented yet)
	

	//return the created project as a response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(project); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	
}

func (ph *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Update a project"))
}

func (ph *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Delete a project"))
}
