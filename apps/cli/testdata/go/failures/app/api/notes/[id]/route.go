package route

import (
	"encoding/json"
	"net/http"
)

type Note struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") == "" {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}

	if r.PathValue("id") == "missing" {
		http.Error(w, "note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Note{ID: r.PathValue("id"), Text: "hello"})
}
