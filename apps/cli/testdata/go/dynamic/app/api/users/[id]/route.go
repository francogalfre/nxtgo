package route

import (
	"encoding/json"
	"net/http"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	user := User{ID: r.PathValue("id"), Name: "Ada"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
