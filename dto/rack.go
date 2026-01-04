package dto

type RackRequest struct {
	WarehouseID int    `json:"warehouse_id" validate:"required,gt=0"`
	Name        string `json:"name" validate:"required"`
}