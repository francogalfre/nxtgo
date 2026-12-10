package route

import (
	"encoding/json"
	"net/http"
)

type note struct {
	Text string `json:"text"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	type response struct {
		A int `json:"a"`
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response{A: 1})
}

func POST(w http.ResponseWriter, r *http.Request) {
	type response struct {
		B string `json:"b"`
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response{B: "b"})
}

func PUT(w http.ResponseWriter, r *http.Request) {
	type note struct {
		Local bool `json:"local"`
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note{Local: true})
}

func PATCH(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note{Text: "t"})
}
