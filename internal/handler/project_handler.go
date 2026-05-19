package handler

import "net/http"

/*
------ProjectHandler is responsible for handling all project related operations such as creating a project, updating a project, deleting a project, and getting a project.

	GetProjects: Get all projects for a user
	GetProjectByID: Get a project by ID
	CreateProject: Create a new project
	UpdateProject: Update a project
	DeleteProject: Delete a project
*/
type ProjectHandler struct{}

func NewProjectHandler() *ProjectHandler {
	return &ProjectHandler{}
}

func (ph *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get all projects for a user"))
}

func (ph *ProjectHandler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get a project by ID"))
}

func (ph *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a new project"))
}

func (ph *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Update a project"))
}

func (ph *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Delete a project"))
}
