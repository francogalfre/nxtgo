package route

import (
	"encoding/json"
	"net/http"

	"example.com/validated/internal/models"
)

type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type Tree[T any] struct {
	Value    T         `json:"value"`
	Children []Tree[T] `json:"children"`
}

type Category struct {
	Name     string     `json:"name" validate:"required"`
	Children []Category `json:"children,omitempty"`
}

type Line struct {
	SKU      string  `json:"sku" validate:"required,uuid"`
	Quantity int     `json:"quantity" validate:"required,gte=1,lte=99"`
	Price    float64 `json:"price" validate:"min=0.5"`
}

type CreateOrderRequest struct {
	Customer  models.Customer `json:"customer"`
	Note      string          `json:"note,omitempty" validate:"omitempty,max=200"`
	Website   string          `json:"website,omitempty" validate:"omitempty,url"`
	Contact   *string         `json:"contact" validate:"required,email"`
	Priority  string          `json:"priority" validate:"oneof=low normal high"`
	Level     int             `json:"level" validate:"oneof=1 2 3"`
	Lines     []Line          `json:"lines" validate:"required,min=1,max=50"`
	Codes     []string        `json:"codes" validate:"len=3"`
	Accepted  bool            `json:"accepted" validate:"required"`
	Discount  *float64        `json:"discount,omitempty" validate:"omitempty,gte=0,lte=100"`
	Tags      []string        `json:"tags,omitempty" validate:"dive,min=1"`
	Confirm   string          `json:"confirm" validate:"eqfield=Note"`
	Category  Category        `json:"category"`
	Lines2    Page[Line]      `json:"lines2"`
	Hierarchy Tree[string]    `json:"hierarchy"`
}

func POST(w http.ResponseWriter, r *http.Request) {
	var order CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": "o_1"})
}
