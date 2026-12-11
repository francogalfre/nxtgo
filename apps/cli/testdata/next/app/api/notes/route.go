package route

import (
	"encoding/json"
	"net/http"

	"example.com/notes/internal/models"
	"example.com/notes/internal/store"
)

type CreateNoteRequest struct {
	Title  string        `json:"title"`
	Body   string        `json:"body,omitempty"`
	Status models.Status `json:"status"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.List())
}

func POST(w http.ResponseWriter, r *http.Request) {
	var req CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(store.Create(req.Title, req.Body, req.Status))
}
