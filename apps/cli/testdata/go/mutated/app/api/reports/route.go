package route

import (
	"encoding/json"
	"maps"
	"net/http"
)

func GET(w http.ResponseWriter, r *http.Request) {
	res := map[string]any{"count": 1, "ok": true}

	if r.URL.Query().Get("full") != "" {
		res["count"] = "lots"
	}

	json.NewEncoder(w).Encode(res)
}

func POST(w http.ResponseWriter, r *http.Request) {
	res := map[string]any{"count": 1}

	maps.Copy(res, map[string]any{"count": "lots"})

	json.NewEncoder(w).Encode(res)
}
