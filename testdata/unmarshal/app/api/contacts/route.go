package route

import (
	"encoding/json"
	"io"
	"net/http"
)

type Contact struct {
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Phone *string  `json:"phone"`
	Tags  []string `json:"tags,omitempty"`
}

type contactCreated struct {
	ID      string  `json:"id"`
	Contact Contact `json:"contact"`
}

func POST(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	var contact Contact
	if err := json.Unmarshal(body, &contact); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	payload, err := json.Marshal(contactCreated{ID: "c_1", Contact: contact})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}
