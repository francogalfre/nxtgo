package route

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func GET(w http.ResponseWriter, r *http.Request) {
	res := map[string]any{"count": 1, "ok": true}

	if r.URL.Query().Get("missing") != "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "missing"})

		return
	}

	writeJSON(w, http.StatusOK, res)
}
