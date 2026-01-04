package handler

import (
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type Handler struct {
	AuthHandler AuthHandler
	UserHandler UserHandler
	CategoryHandler CategoryHandler
	WarehouseHandler WarehouseHandler
	RackHandler RackHandler
	ItemHandler ItemHandler
	SalesHandler SalesHandler
	StockHandler StockHandler
	ReportHandler ReportHandler
}

func NewHandler(service service.Service, log *zap.Logger, config utils.Configuration) Handler {
	return Handler{
		AuthHandler: NewAuthHandler(service, log, config),
		UserHandler: NewUserHandler(service, log, config),
		CategoryHandler: NewCategoryHandler(service, log, config),
		WarehouseHandler: NewWarehouseHandler(service, log, config),
		RackHandler: NewRackHandler(service, log, config),
		ItemHandler: NewItemHandler(service, log, config),
		SalesHandler: NewSalesHandler(service, log, config),
		StockHandler: NewStockHandler(service, log, config),
		ReportHandler: NewReportHandler(service, log, config),
	}
}