package models

import "time"

type Timestamps struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Note struct {
	Timestamps
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author Author `json:"author"`
}

type Author struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}
