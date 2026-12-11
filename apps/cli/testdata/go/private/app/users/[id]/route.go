package route

import (
	"encoding/json"
	"net/http"
)

type apiError struct {
	Code int `json:"code"`
}

func POST(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiError{Code: 400})
}
