package service

import (
	"github.com/project-app-inventory-restapi-golang/repository"
	"go.uber.org/zap"
)

type Service struct {
	UserService UserService
	AuthService AuthService
	CategoryService CategoryService
	WarehouseService WarehouseService
	RackService RackService
	ItemService ItemService
	SalesService SalesService
	StockService StockService
	ReportService ReportService
}

func NewService(repo repository.Repository, log *zap.Logger) Service {
	return Service{
		UserService: NewUserService(repo, log),
		AuthService: NewAuthService(repo, log),
		CategoryService: NewCategoryService(repo, log),
		WarehouseService: NewWarehouseService(repo, log),
		RackService: NewRackService(repo, log),
		ItemService: NewItemService(repo, log),
		SalesService: NewSalesService(repo, log),
		StockService: NewStockService(repo, log),
		ReportService: NewReportService(repo, log),
	}
}