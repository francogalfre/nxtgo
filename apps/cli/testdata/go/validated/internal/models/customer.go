package models

type Address struct {
	Street  string `json:"street" validate:"required,max=120"`
	City    string `json:"city" validate:"required"`
	Country string `json:"country" validate:"len=2"`
}

type Customer struct {
	Name    string   `json:"name" validate:"required,min=2,max=80"`
	Email   string   `json:"email" validate:"required,email"`
	Address *Address `json:"address,omitempty"`
}
