package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/project-app-inventory-restapi-golang/database"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type StockRepository interface{
	GetAll(query dto.StockQuery) ([]model.StockMovement, int, error)
	GetByID(id int) (*model.StockMovement, error)
	Restock(stock dto.StockRequest) error
	Adjustment(stock dto.StockRequest) error
	Return(stock dto.StockRequest) error
}

type stockRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewStockRepository(db database.PgxIface, log *zap.Logger) StockRepository {
	return &stockRepository{
		db:     db,
		Logger: log,
	}
}

func (r *stockRepository) GetAll(query dto.StockQuery) ([]model.StockMovement, int, error) {
	var offset int
	offset = (query.Page - 1) * query.Limit
	
	// Get total data for pagination
	var total int
	countQuery := `SELECT COUNT(*) FROM stock_movements WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count stock movements: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	sql := `SELECT sm.id, sm.item_id, i.name, sm.quantity, sm.type, 
	sm.reference, sm.reference_id, sm.created_at, sm.updated_at
	FROM stock_movements sm
	LEFT JOIN items i ON sm.item_id = i.id
	WHERE sm.deleted_at IS NULL`
	
	if query.Type != "" && !query.All && query.Limit > 0 {
		sql += ` AND sm.type = $1 LIMIT $2 OFFSET $3`
		rows, err = r.db.Query(context.Background(), sql, query.Type, query.Limit, offset)
	} else if query.Type == "" && !query.All && query.Limit > 0 {
		sql += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.Query(context.Background(), sql, query.Limit, offset)
	} else {
		rows, err = r.db.Query(context.Background(), sql)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all stock movements: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var stockMovement []model.StockMovement
	for rows.Next() {
		var s model.StockMovement
		err := rows.Scan(&s.ID, &s.ItemID, &s.ItemName, &s.Quantity, &s.Type, &s.Reference, &s.ReferenceID, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan stock rows: ", zap.Error(err))
			return nil, 0, err
		}
		stockMovement = append(stockMovement, s)
	}
	return stockMovement, total, nil
}

func (r *stockRepository) GetByID(id int) (*model.StockMovement, error) {
	query := `SELECT sm.id, sm.item_id, i.name, sm.quantity, sm.type, 
	sm.reference, sm.reference_id, sm.created_at, sm.updated_at
	FROM stock_movements sm
	LEFT JOIN items i ON sm.item_id = i.id
	WHERE sm.id = $1 AND sm.deleted_at IS NULL`

	var s model.StockMovement
	err := r.db.QueryRow(context.Background(), query, id).Scan(&s.ID, &s.ItemID, &s.ItemName, &s.Quantity, &s.Type, &s.Reference, &s.ReferenceID, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found stock movement: ", zap.Error(err))
		return nil, utils.ErrNotFound("stock movement")
	}
	if err != nil {
		r.Logger.Error("Error query get stock movement by id: ", zap.Error(err))
		return nil, err
	}
	
	return &s, nil
}

func (r *stockRepository) Restock(stock dto.StockRequest) error {
	// Handle db transaction
	tx, err := r.db.Begin(context.Background()); 
	if err != nil {
		r.Logger.Error("Error start db transaction: ", zap.Error(err))
		return err
	}
	defer func() {
		switch err {
		case nil:
			err = tx.Commit(context.Background())
			r.Logger.Error("Error commit db transaction: ", zap.Error(err))
		default:
			_ = tx.Rollback(context.Background())
		}
	}()

	// Create stock movement
	query := "INSERT INTO stock_movements (item_id, quantity, type, reference, recorded_by) VALUES ($1, $2, 'in', 'purchase', $3)"
	if _, err = tx.Exec(context.Background(), query, stock.ItemID, stock.Quantity, stock.RecordedBy); err != nil {
		r.Logger.Error("Error query restock: ", zap.Error(err))
		return err
	}

	// Update item stock
	query = "UPDATE items SET stock = stock + $1 WHERE id = $2"
	if _, err = tx.Exec(context.Background(), query, stock.Quantity, stock.ItemID); err != nil {
		r.Logger.Error("Error query update stock: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *stockRepository) Adjustment(stock dto.StockRequest) error {
	// Handle db transaction
	tx, err := r.db.Begin(context.Background()); 
	if err != nil {
		r.Logger.Error("Error start db transaction: ", zap.Error(err))
		return err
	}
	defer func() {
		switch err {
		case nil:
			err = tx.Commit(context.Background())
			r.Logger.Error("Error commit db transaction: ", zap.Error(err))
		default:
			_ = tx.Rollback(context.Background())
		}
	}()

	// Create stock movement
	query := "INSERT INTO stock_movements (item_id, quantity, type, reference, recorded_by) VALUES ($1, $2, 'out', 'adjustment', $3)"
	if _, err = tx.Exec(context.Background(), query, stock.ItemID, stock.Quantity, stock.RecordedBy); err != nil {
		r.Logger.Error("Error query adjustment: ", zap.Error(err))
		return err
	}

	// Update item stock
	query = "UPDATE items SET stock = stock - $1 WHERE id = $2"
	if _, err = tx.Exec(context.Background(), query, stock.Quantity, stock.ItemID); err != nil {
		r.Logger.Error("Error query update stock: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *stockRepository) Return(stock dto.StockRequest) error {
	// Handle db transaction
	tx, err := r.db.Begin(context.Background()); 
	if err != nil {
		r.Logger.Error("Error start db transaction: ", zap.Error(err))
		return err
	}
	defer func() {
		switch err {
		case nil:
			err = tx.Commit(context.Background())
			r.Logger.Error("Error commit db transaction: ", zap.Error(err))
		default:
			_ = tx.Rollback(context.Background())
		}
	}()

	// Create stock movement
	query := "INSERT INTO stock_movements (item_id, quantity, type, reference, recorded_by) VALUES ($1, $2, 'in', 'return', $3)"
	if _, err = tx.Exec(context.Background(), query, stock.ItemID, stock.Quantity, stock.RecordedBy); err != nil {
		r.Logger.Error("Error query return: ", zap.Error(err))
		return err
	}

	// Update item stock
	query = "UPDATE items SET stock = stock + $1 WHERE id = $2"
	if _, err = tx.Exec(context.Background(), query, stock.Quantity, stock.ItemID); err != nil {
		r.Logger.Error("Error query update stock: ", zap.Error(err))
		return err
	}

	return nil
}