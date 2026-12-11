package route

import (
	"encoding/json"
	"net/http"

	"example.com/notes/internal/models"
	"example.com/notes/internal/store"
)

func GET(w http.ResponseWriter, r *http.Request) {
	byStatus := map[models.Status]int{}

	for _, n := range store.List() {
		byStatus[n.Status]++
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"total":    len(store.List()),
		"byStatus": byStatus,
	})
}
