package route

import (
	"encoding/json"
	"net/http"

	"example.com/locations/internal/models"
)

type noteResponse struct {
	Note  models.Note `json:"note"`
	Links noteLinks   `json:"links"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	notes := loadNotes()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	note := models.Note{ID: 1, Title: input.Title, Author: models.Author{Email: input.AuthorEmail}}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(noteResponse{Note: note, Links: noteLinks{Self: "/api/notes/1"}})
}

func loadNotes() []models.Note {
	return nil
}
