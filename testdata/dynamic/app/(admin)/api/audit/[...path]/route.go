package route

import (
	"encoding/json"
	"net/http"
)

type auditEntry struct {
	Path     []string `json:"path"`
	Accessed bool     `json:"accessed"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	entry := auditEntry{Path: ParamValues(r, "path"), Accessed: true}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}
