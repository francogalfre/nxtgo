package route

import "net/http"

type Page[T any] struct {
	Items []T     `json:"items"`
	Total int     `json:"total"`
	Next  *string `json:"next"`
}

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type newTask struct {
	Title string `json:"title"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	page := Page[Task]{Items: loadTasks()}
	WriteJSON(w, http.StatusOK, page)
}

func PATCH(w http.ResponseWriter, r *http.Request) {
	input, err := ReadJSON[newTask](r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	WriteJSON(w, http.StatusOK, Task{ID: "t_1", Title: input.Title})
}

func loadTasks() []Task {
	return nil
}
