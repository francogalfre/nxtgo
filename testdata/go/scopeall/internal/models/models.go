package models

import "example.com/scopeall/internal/audit"

type Ping struct {
	OK bool `json:"ok"`
}

type Account struct {
	ID    string      `json:"id"`
	Email string      `json:"email"`
	Plan  Plan        `json:"plan"`
	Audit audit.Entry `json:"audit"`
}

type Plan string

const (
	PlanFree Plan = "free"
	PlanPro  Plan = "pro"
)

type Event interface {
	Name() string
}
