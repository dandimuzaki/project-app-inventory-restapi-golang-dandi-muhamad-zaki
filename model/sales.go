package model

type SaleItem struct {
	ItemID    int     `json:"item_id" validate:"required,gt=0"`
	ItemName  string  `json:"item_name"`
	ItemPrice float64 `json:"item_price"`
	Quantity  int     `json:"quantity" validate:"required,gt=0"`
	SubTotal  float64 `json:"subtotal"`
}

type Sales struct {
	Model
	RecordedBy int        `json:"recorded_by" validate:"required,gt=0"`
	TotalPrice float64    `json:"total_price"`
	Items      []SaleItem `json:"items" validate:"required,min=1"`
}