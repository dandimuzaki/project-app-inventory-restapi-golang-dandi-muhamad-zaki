package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/project-app-inventory-restapi-golang/database"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type ItemRepository interface{
	GetAll(q dto.ItemQuery) ([]model.Item, int, error)
	GetByID(id int) (*model.Item, error)
	Create(Item model.Item) (*model.Item, error)
	Update(id int, w *model.Item) error
	Delete(id int) error
}

type itemRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewItemRepository(db database.PgxIface, log *zap.Logger) ItemRepository {
	return &itemRepository{
		db:     db,
		Logger: log,
	}
}

func (r *itemRepository) GetAll(q dto.ItemQuery) ([]model.Item, int, error) {
	var offset int
	offset = (q.Page - 1) * q.Limit
	
	// Get total data for pagination
	var total int
	countQuery := `SELECT COUNT(*) FROM items WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count items: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	query := `SELECT id, category_id, rack_id, name, description, price, stock, unit, created_at, updated_at FROM items WHERE deleted_at IS NULL`

	if q.Threshold != nil && !q.All && q.Limit > 0 {
		query += ` AND stock <= $1 LIMIT $2 OFFSET $3`
		rows, err = r.db.Query(context.Background(), query, q.Threshold, q.Limit, offset)
	} else if q.Threshold == nil && !q.All && q.Limit > 0 {
		query += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.Query(context.Background(), query, q.Limit, offset)
	} else {
		rows, err = r.db.Query(context.Background(), query)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all items: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item model.Item
		err := rows.Scan(&item.ID, &item.CategoryID, &item.RackID, &item.Name,
			&item.Description, &item.Price, &item.Stock, &item.Unit, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan item: ", zap.Error(err))
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *itemRepository) GetByID(id int) (*model.Item, error) {
	var item model.Item
	query := "SELECT id, category_id, rack_id, name, description, price, stock, unit, created_at, updated_at FROM items WHERE id = $1 AND deleted_at IS NULL"

	err := r.db.QueryRow(context.Background(), query, id).Scan(&item.ID, &item.CategoryID, &item.RackID, 
		&item.Name, &item.Description, &item.Price, &item.Stock, &item.Unit, &item.CreatedAt, &item.UpdatedAt)

	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found item: ", zap.Error(err))
		return nil, utils.ErrNotFound("item")
	}

	if err != nil {
		r.Logger.Error("Error query get item by id: ", zap.Error(err))
		return nil, err
	}

	return &item, nil
}

func (r *itemRepository) Create(item model.Item) (*model.Item, error) {
	query := `
		INSERT INTO items (category_id, rack_id, name, description, price, stock, unit, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 0, $6, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(context.Background(), query, item.CategoryID, item.RackID, item.Name,
	item.Description, item.Price, item.Unit).Scan(&item.ID)
	if err != nil {
		r.Logger.Error("Error query create item: ", zap.Error(err))
		return nil, err
	}

	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	return &item, nil
}

func (r *itemRepository) Update(id int, item *model.Item) error {
	query := `
		UPDATE items
		SET category_id = COALESCE($1, category_id), 
		rack_id = COALESCE($2, rack_id), 
		name = COALESCE($3, name),
		description = COALESCE($4, description),
		price = COALESCE($5, price),
		unit = COALESCE($6, unit),
		updated_at = NOW()
		WHERE id = $7 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query,
		&item.CategoryID, &item.RackID, &item.Name, &item.Description, &item.Price, &item.Unit, id,
	)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found item: ", zap.Error(err))
		return utils.ErrNotFound("item")
	}

	if err != nil {
		r.Logger.Error("Error query update item: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *itemRepository) Delete(id int) error {
	query := `
		UPDATE items
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query, id)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found item: ", zap.Error(err))
		return utils.ErrNotFound("item")
	}

	if err != nil {
		r.Logger.Error("Error query delete item: ", zap.Error(err))
		return err
	}

	return nil
}