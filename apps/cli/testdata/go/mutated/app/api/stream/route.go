package route

import (
	"encoding/json"
	"net/http"
)

type Event struct {
	ID int `json:"id"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	encoder := json.NewEncoder(w)
	encoder.Encode(Event{ID: 1})

	if r.URL.Query().Get("full") != "" {
		encoder.Encode(Event{ID: 2})
	}
}
