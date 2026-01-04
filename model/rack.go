package model

type Rack struct {
	Model
	WarehouseID int    `json:"warehouse_id"`
	Name        string `json:"name"`
}