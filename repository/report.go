package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/project-app-inventory-restapi-golang/database"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type ReportRepository interface{
	GetReport() (*model.Report, error)
}

type reportRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewReportRepository(db database.PgxIface, log *zap.Logger) ReportRepository {
	return &reportRepository{
		db: db,
		Logger: log,
	}
}

func (r *reportRepository) GetReport() (*model.Report, error) {
	var report model.Report
	query := `SELECT count(i.id) AS total_item,
	sum(i.stock) AS total_stock,
	sum(si.quantity) AS total_sold,
	sum(si.quantity * i.price) AS total_revenue
	FROM sale_items si
	RIGHT JOIN sales s ON si.sale_id = s.id
	RIGHT JOIN items i ON si.item_id = i.id
	WHERE s.deleted_at IS NULL`

	err := r.db.QueryRow(context.Background(), query).Scan(&report.TotalItem, &report.TotalStock, &report.TotalSold, &report.TotalRevenue)

	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found report: ", zap.Error(err))
		return nil, utils.ErrNotFound("report")
	}

	if err != nil {
		r.Logger.Error("Error query get report: ", zap.Error(err))
		return nil, err
	}

	return &report, nil
}