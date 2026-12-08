package route

import (
	"encoding/json"
	"net/http"
)

var reportCache = map[string]any{}

func GET(w http.ResponseWriter, r *http.Request) {
	report := loadReport(r.URL.Query().Get("kind"))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

func loadReport(kind string) any {
	return reportCache[kind]
}
