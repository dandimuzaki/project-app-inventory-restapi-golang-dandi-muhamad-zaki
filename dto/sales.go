package dto

import "time"

type SalesRow struct {
	ID        int       `json:"sale_id"`
	RecordedBy    int       `json:"recorded_by"`
	ItemID    int       `json:"item_id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetSalesQuery struct {
	RecordedBy int
}