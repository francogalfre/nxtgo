package route

import (
	"encoding/json"
	"net/http"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Kind string

const KindUser Kind = "user"

type Member struct {
	ID       int64   `json:"id"`
	Active   *bool   `json:"active" validate:"required"`
	Age      *int    `json:"age,omitempty" validate:"required"`
	Alias    *string `json:"alias" validate:"required"`
	Avatar   []byte  `json:"avatar" validate:"required"`
	Seats    *int    `json:"seats,omitempty" validate:"omitempty,min=1"`
	Backup   *string `json:"backup,omitempty" validate:"omitempty,email"`
	Kind     Kind    `json:"kind" validate:"required"`
	Role     Role    `json:"role" validate:"required,oneof=admin member"`
	Fallback Role    `json:"fallback" validate:"omitempty,oneof=admin member"`
	Second   Role    `json:"second,omitempty" validate:"required"`
}

func POST(w http.ResponseWriter, r *http.Request) {
	save(w, r)
}

func PUT(w http.ResponseWriter, r *http.Request) {
	save(w, r)
}

func save(w http.ResponseWriter, r *http.Request) {
	var member Member
	if err := json.NewDecoder(r.Body).Decode(&member); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(member)
}
