package ping

import (
	"encoding/json"
	"net/http"

	"example.com/scopeall/internal/models"
)

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.Ping{OK: true})
}
