package models

type Item struct {
	Name string   `json:"name" validate:"required"`
	Tags []string `json:"tags,omitempty"`
}

type ErrorBody struct {
	Message string `json:"message"`
}
