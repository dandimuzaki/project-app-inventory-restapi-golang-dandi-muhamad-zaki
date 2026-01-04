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

type SalesRepository interface{
	GetAll(query dto.GetSalesQuery) ([]model.Sales, int, error)
	GetByID(id int) (*model.Sales, error)
	Create(sales model.Sales) (*int, error)
}

type salesRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewSalesRepository(db database.PgxIface, log *zap.Logger) SalesRepository {
	return &salesRepository{
		db:     db,
		Logger: log,
	}
}

func (r *salesRepository) GetAll(query dto.GetSalesQuery) ([]model.Sales, int, error) {
	// Get total data
	var total int
	countQuery := `SELECT COUNT(*) FROM sales WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count sales: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	sql := `SELECT si.sale_id, s.recorded_by,
	si.item_id, i.name, i.price, si.quantity,
	s.created_at, s.updated_at
	FROM sale_items si
	LEFT JOIN sales s ON si.sale_id = s.id
	LEFT JOIN items i ON si.item_id = i.id 
	WHERE s.deleted_at IS NULL`
	
	if query.RecordedBy != 0 {
		sql += ` AND s.recorded_by = $1`
		rows, err = r.db.Query(context.Background(), sql, query.RecordedBy)
	} else {
		rows, err = r.db.Query(context.Background(), sql)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all sales: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var sales []model.Sales
	var sale = make(map[int]*model.Sales)
	for rows.Next() {
		var s dto.SalesRow
		err := rows.Scan(&s.ID, &s.RecordedBy, &s.ItemID, &s.Name, &s.Price, &s.Quantity, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan sales rows: ", zap.Error(err))
			return nil, 0, err
		}
		if val, ok := sale[s.ID]; ok {
			val.Items = append(val.Items, model.SaleItem{
				ItemID: s.ItemID,
				ItemName: s.Name,
				ItemPrice: s.Price,
				Quantity: s.Quantity,
				SubTotal: s.Price * float64(s.Quantity),
			})
			val.TotalPrice += s.Price * float64(s.Quantity)
		} else {
			var newSale model.Sales
			newSale.ID = s.ID
			newSale.RecordedBy = s.RecordedBy
			newSale.CreatedAt = s.CreatedAt
			newSale.UpdatedAt = s.UpdatedAt
			newSale.Items = append(newSale.Items, model.SaleItem{
				ItemID: s.ItemID,
				ItemName: s.Name,
				ItemPrice: s.Price,
				Quantity: s.Quantity,
				SubTotal: s.Price * float64(s.Quantity),
			})
			newSale.TotalPrice += s.Price * float64(s.Quantity)
			sale[s.ID] = &newSale
		}
	}
	for _, s := range sale {
		sales = append(sales, *s)
	}
	return sales, total, nil
}

func (r *salesRepository) GetByID(id int) (*model.Sales, error) {
	query := `SELECT si.sale_id, s.recorded_by,
	si.item_id, i.name, i.price, si.quantity,
	s.created_at, s.updated_at
	FROM sale_items si
	LEFT JOIN sales s ON si.sale_id = s.id
	LEFT JOIN items i ON si.item_id = i.id 
	WHERE si.sale_id = $1 AND s.deleted_at IS NULL`

	rows, err := r.db.Query(context.Background(), query, id)
	if err != nil {
		r.Logger.Error("Error query get sales by id: ", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var sales model.Sales
	for rows.Next() {
		var s dto.SalesRow
		err := rows.Scan(&s.ID, &s.RecordedBy, &s.ItemID, &s.Name, &s.Price, &s.Quantity, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan sales rows: ", zap.Error(err))
			return nil, err
		}
		sales.ID = s.ID
		sales.RecordedBy = s.RecordedBy
		sales.CreatedAt = s.CreatedAt
		sales.UpdatedAt = s.UpdatedAt
		sales.Items = append(sales.Items, model.SaleItem{
				ItemID: s.ItemID,
				ItemName: s.Name,
				ItemPrice: s.Price,
				Quantity: s.Quantity,
				SubTotal: s.Price * float64(s.Quantity),
		})
	}

	if sales.ID == 0 {
		r.Logger.Error("Error not found sales: ", zap.Error(err))
		return nil, utils.ErrNotFound("sales")
	}

	return &sales, nil
}

func (r *salesRepository) Create(sales model.Sales) (*int, error) {
	// Handle db transaction
	tx, err := r.db.Begin(context.Background()); 
	if err != nil {
		r.Logger.Error("Error start db transaction: ", zap.Error(err))
		return nil, err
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

	// Create sales
	query := "INSERT INTO sales (recorded_by) VALUES ($1) RETURNING id"
	if err = tx.QueryRow(context.Background(), query, sales.RecordedBy).Scan(&sales.ID); err != nil {
		r.Logger.Error("Error query create sales: ", zap.Error(err))
		return nil, err
	}

	// Create sale_items
	for _, item := range sales.Items {
		query = "INSERT INTO sale_items (sale_id, item_id, quantity) VALUES ($1, $2, $3)"
		if _, err = tx.Exec(context.Background(), query, sales.ID, item.ItemID, item.Quantity); err != nil {
			r.Logger.Error("Error query create sale_items: ", zap.Error(err))
			return nil, err
		}
	}

	// Create stock_movement
	for _, item := range sales.Items {
		query = "INSERT INTO stock_movements (item_id, quantity, type, reference, reference_id, recorded_by) VALUES ($1, $2, 'out', 'sales', $3, $4)"
		if _, err = tx.Exec(context.Background(), query, item.ItemID, item.Quantity, sales.ID, sales.RecordedBy); err != nil {
			r.Logger.Error("Error query create stock movement: ", zap.Error(err))
			return nil, err
		}
	}

	// Update item stock
	for _, item := range sales.Items {
		query = "UPDATE items SET stock = stock - $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL"
		if _, err = tx.Exec(context.Background(), query, item.Quantity, item.ItemID); err != nil {
			r.Logger.Error("Error query update item stock: ", zap.Error(err))
			return nil, err
		}
	}

	return &sales.ID, nil
}