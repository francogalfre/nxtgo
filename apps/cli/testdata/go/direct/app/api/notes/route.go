package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type createNoteRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	notes := listNotes(limit)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	note := Note{ID: 1, Title: input.Title, Body: input.Body, CreatedAt: time.Now()}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(note)
}

func listNotes(limit int) []Note {
	if limit <= 0 {
		return nil
	}
	return make([]Note, 0, limit)
}
