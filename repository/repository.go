package repository

import (
	"github.com/project-app-inventory-restapi-golang/database"
	"go.uber.org/zap"
)

type Repository struct {
	UserRepo UserRepository
	SessionRepo SessionRepository
	CategoryRepo CategoryRepository
	WarehouseRepo WarehouseRepository
	RackRepo RackRepository
	ItemRepo ItemRepository
	SalesRepo SalesRepository
	StockRepo StockRepository
	ReportRepo ReportRepository
}

func NewRepository(db database.PgxIface, log *zap.Logger) Repository {
	return Repository{
		UserRepo: NewUserRepository(db, log),
		SessionRepo: NewSessionRepository(db, log),
		CategoryRepo: NewCategoryRepository(db, log),
		WarehouseRepo: NewWarehouseRepository(db, log),
		RackRepo: NewRackRepository(db, log),
		ItemRepo: NewItemRepository(db, log),
		SalesRepo: NewSalesRepository(db, log),
		StockRepo: NewStockRepository(db, log),
		ReportRepo: NewReportRepository(db, log),
	}
}