package model

type StockMovement struct {
	Model
	ItemID      int    `json:"item_id"`
	ItemName    string `json:"item_name,omitempty"`
	Quantity    int    `json:"quantity"`
	Type        string `json:"type"`
	Reference   string `json:"reference"`
	ReferenceID *int   `json:"reference_id,omitempty"`
}