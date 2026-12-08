package route

import "net/http"

type Project struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived"`
}

type projectInput struct {
	Name string `json:"name"`
}

type projectList struct {
	Projects []Project `json:"projects"`
	Total    int       `json:"total"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	projects := loadProjects()
	writeJSON(w, http.StatusOK, projectList{Projects: projects, Total: len(projects)})
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input projectInput
	if err := readJSON(r, &input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, Project{ID: "p_1", Name: input.Name})
}

func loadProjects() []Project {
	return nil
}
