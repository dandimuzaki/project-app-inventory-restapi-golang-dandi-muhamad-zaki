package model

type Item struct {
	Model
	CategoryID  int     `json:"category_id"`
	RackID      int     `json:"rack_id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock,omitempty"`
	Unit        *string `json:"unit,omitempty"`
}