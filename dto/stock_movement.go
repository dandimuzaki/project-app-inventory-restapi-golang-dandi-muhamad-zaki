package dto

type StockRequest struct {
	ItemID     int `json:"item_id" validate:"required,gt=0"`
	Quantity   int `json:"quantity" validate:"required,gt=0"`
	RecordedBy int `json:"recorded_by" validate:"required,gt=0"`
}

type StockQuery struct {
	Limit int
	Page  int
	All   bool
	Type  string
}