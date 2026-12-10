package route

import (
	"encoding/json"
	"net/http"

	"example.com/client/internal/models"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.Header().Set("Content-Type", "application/json")

	if id == "" {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorBody{Message: "no such user"})
		return
	}

	json.NewEncoder(w).Encode(User{ID: id})
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
