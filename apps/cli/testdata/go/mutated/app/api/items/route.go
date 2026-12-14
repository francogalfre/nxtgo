package route

import (
	"encoding/json"
	"net/http"
)

type Item struct {
	ID int `json:"id"`
}

func reset(items *[]Item) {
	*items = nil
}

func GET(w http.ResponseWriter, r *http.Request) {
	items := []Item{}

	reset(&items)

	json.NewEncoder(w).Encode(items)
}
