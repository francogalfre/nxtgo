package route

import (
	"encoding/json"
	"net/http"
)

func GET(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	tags := r.URL.Query()["tag"]

	json.NewEncoder(w).Encode(map[string]any{"query": query, "tags": tags})
}
