package dto

type ItemRequest struct {
	CategoryID  int     `json:"category_id" validate:"required,gt=0"`
	RackID      int     `json:"rack_id" validate:"required,gt=0"`
	Name        string  `json:"name" validate:"required"`
	Description *string `json:"description"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Unit        *string `json:"unit,omitempty"`
}

type ItemQuery struct {
	Page      int
	Limit     int
	All       bool
	Threshold *int
}