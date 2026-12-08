package route

import (
	"encoding/json"
	"net/http"
)

type OrderStatus string

const (
	OrderPending OrderStatus = "pending"
	OrderPaid    OrderStatus = "paid"
	OrderShipped OrderStatus = "shipped"
)

type Order struct {
	ID     string      `json:"id"`
	Total  float64     `json:"total"`
	Status OrderStatus `json:"status"`
}

type newOrder struct {
	Items []string `json:"items"`
}

type validationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input newOrder
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if len(input.Items) == 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode([]validationError{{Field: "items", Message: "add at least one item"}})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(Order{ID: "o_1", Status: OrderPending})
}
