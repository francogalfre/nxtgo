package route

import (
	"encoding/json"
	"io"
	"net/http"
)

type Item struct {
	ID int `json:"id"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("raw") != "" {
		io.WriteString(w, "raw")
		return
	}

	json.NewEncoder(w).Encode(Item{ID: 1})
}

func reject(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	reject(w, r)
	json.NewEncoder(w).Encode(Item{ID: 1})
}

func PATCH(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("id") == "" {
		http.NotFound(w, r)
		return
	}

	json.NewEncoder(w).Encode(Item{ID: 1})
}
