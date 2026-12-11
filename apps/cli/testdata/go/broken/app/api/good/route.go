package route

import (
	"encoding/json"
	"net/http"
)

type Note struct {
	ID   string `json:"id"`
	Body string `json:"body"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Note{ID: "1", Body: "hello"})
}
