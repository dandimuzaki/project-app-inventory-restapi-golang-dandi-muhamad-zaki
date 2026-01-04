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

type RackRepository interface{
	GetAll(page, limit int, all bool) ([]model.Rack, int, error)
	GetByID(id int) (*model.Rack, error)
	Create(Rack model.Rack) (*model.Rack, error)
	Update(id int, w *model.Rack) error
	Delete(id int) error
}

type rackRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewRackRepository(db database.PgxIface, log *zap.Logger) RackRepository {
	return &rackRepository{
		db:     db,
		Logger: log,
	}
}

func (r *rackRepository) GetAll(page, limit int, all bool) ([]model.Rack, int, error) {
	var offset int
	offset = (page - 1) * limit
	
	// Get total data for pagination
	var total int
	countQuery := `SELECT COUNT(*) FROM racks WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count racks: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	query := `SELECT id, warehouse_id, name, created_at, updated_at FROM racks WHERE deleted_at IS NULL`

	if !all && limit > 0 {
		query += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.Query(context.Background(), query, limit, offset)
	} else {
		rows, err = r.db.Query(context.Background(), query)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all racks: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var racks []model.Rack
	for rows.Next() {
		var rack model.Rack
		err := rows.Scan(&rack.ID, &rack.WarehouseID, &rack.Name, &rack.CreatedAt, &rack.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan rack: ", zap.Error(err))
			return nil, 0, err
		}
		racks = append(racks, rack)
	}
	return racks, total, nil
}

func (r *rackRepository) GetByID(id int) (*model.Rack, error) {
	var rack model.Rack
	query := "SELECT id, warehouse_id, name, created_at, updated_at FROM racks WHERE id = $1 AND deleted_at IS NULL"

	err := r.db.QueryRow(context.Background(), query, id).Scan(&rack.ID, &rack.WarehouseID, &rack.Name, &rack.CreatedAt, &rack.UpdatedAt)

	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found rack: ", zap.Error(err))
		return nil, utils.ErrNotFound("rack")
	}

	if err != nil {
		r.Logger.Error("Error query get rack by id: ", zap.Error(err))
		return nil, err
	}

	return &rack, nil
}

func (r *rackRepository) Create(rack model.Rack) (*model.Rack, error) {
	query := `
		INSERT INTO racks (warehouse_id, name, created_at, updated_at)
		VALUES ($1, $2, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(context.Background(), query, rack.WarehouseID, rack.Name).Scan(&rack.ID)
	if err != nil {
		r.Logger.Error("Error query create Rack: ", zap.Error(err))
		return nil, err
	}

	rack.CreatedAt = time.Now()
	rack.UpdatedAt = time.Now()
	return &rack, nil
}

func (r *rackRepository) Update(id int, rack *model.Rack) error {
	query := `
		UPDATE racks
		SET warehouse_id = COALESCE($1, warehouse_id), 
		name = COALESCE($2, name),
		updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query,
		&rack.WarehouseID, &rack.Name, id,
	)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found rack: ", zap.Error(err))
		return utils.ErrNotFound("rack")
	}

	if err != nil {
		r.Logger.Error("Error query update rack: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *rackRepository) Delete(id int) error {
	query := `
		UPDATE racks
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query, id)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found rack: ", zap.Error(err))
		return utils.ErrNotFound("rack")
	}

	if err != nil {
		r.Logger.Error("Error query delete rack: ", zap.Error(err))
		return err
	}

	return nil
}