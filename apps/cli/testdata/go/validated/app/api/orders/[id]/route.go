package route

import (
	"encoding/json"
	"net/http"
)

type UpdateOrderRequest struct {
	Status string `json:"status" validate:"oneof='in transit' delivered"`
}

func PUT(w http.ResponseWriter, r *http.Request) {
	_ = r.PathValue("id")
	_ = r.URL.Query().Get("notify")

	var update UpdateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(update)
}
