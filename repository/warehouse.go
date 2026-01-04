package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/project-app-inventory-restapi-golang/database"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type WarehouseRepository interface{
	GetAll(page, limit int, all bool) ([]model.Warehouse, int, error)
	GetByID(id int) (*model.Warehouse, error)
	Create(warehouse model.Warehouse) (*model.Warehouse, error)
	Update(id int, w *model.Warehouse) error
	Delete(id int) error
}

type warehouseRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewWarehouseRepository(db database.PgxIface, log *zap.Logger) WarehouseRepository {
	return &warehouseRepository{
		db:     db,
		Logger: log,
	}
}

func (r *warehouseRepository) GetAll(page, limit int, all bool) ([]model.Warehouse, int, error) {
	var offset int
	offset = (page - 1) * limit
	
	// Get total data for pagination
	var total int
	countQuery := `SELECT COUNT(*) FROM warehouses WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count warehouses: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	query := `SELECT id, name, created_at, updated_at FROM warehouses WHERE deleted_at IS NULL`

	if !all && limit > 0 {
		query += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.Query(context.Background(), query, limit, offset)
	} else {
		rows, err = r.db.Query(context.Background(), query)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all warehouses: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var warehouses []model.Warehouse
	for rows.Next() {
		var w model.Warehouse
		err := rows.Scan(&w.ID, &w.Name, &w.CreatedAt, &w.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan warehouse: ", zap.Error(err))
			return nil, 0, err
		}
		warehouses = append(warehouses, w)
	}
	return warehouses, total, nil
}

func (r *warehouseRepository) GetByID(id int) (*model.Warehouse, error) {
	var warehouse model.Warehouse
	query := "SELECT id, name, created_at, updated_at FROM warehouses WHERE id = $1 AND deleted_at IS NULL"

	err := r.db.QueryRow(context.Background(), query, id).Scan(&warehouse.ID, &warehouse.Name, &warehouse.CreatedAt, &warehouse.UpdatedAt)

	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found warehouse: ", zap.Error(err))
		return nil, utils.ErrNotFound("warehouse")
	}

	if err != nil {
		r.Logger.Error("Error query get warehouse by id: ", zap.Error(err))
		return nil, err
	}

	return &warehouse, nil
}

func (r *warehouseRepository) Create(warehouse model.Warehouse) (*model.Warehouse, error) {
	query := `
		INSERT INTO warehouses (name, created_at, updated_at)
		VALUES ($1, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(context.Background(), query, warehouse.Name).Scan(&warehouse.ID)
	if err != nil {
		r.Logger.Error("Error query create warehouse: ", zap.Error(err))
		return nil, err
	}

	warehouse.CreatedAt = time.Now()
	warehouse.UpdatedAt = time.Now()
	return &warehouse, nil
}

func (r *warehouseRepository) Update(id int, w *model.Warehouse) error {
	query := `
		UPDATE warehouses
		SET name = COALESCE($1, name),
		updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query,
		&w.Name, id,
	)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found warehouse: ", zap.Error(err))
		return utils.ErrNotFound("warehouse")
	}

	if err != nil {
		r.Logger.Error("Error query update warehouse: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *warehouseRepository) Delete(id int) error {
	query := `
		UPDATE warehouses
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query, id)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found warehouse: ", zap.Error(err))
		return utils.ErrNotFound("warehouse")
	}

	if err != nil {
		r.Logger.Error("Error query delete warehouse: ", zap.Error(err))
		return err
	}

	return nil
}