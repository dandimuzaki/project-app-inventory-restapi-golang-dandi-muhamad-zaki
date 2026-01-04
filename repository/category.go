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

type CategoryRepository interface{
	GetAll(page, limit int, all bool) ([]model.Category, int, error)
	GetByID(id int) (*model.Category, error)
	Create(Category model.Category) (*model.Category, error)
	Update(id int, w *model.Category) error
	Delete(id int) error
}

type categoryRepository struct {
	db     database.PgxIface
	Logger *zap.Logger
}

func NewCategoryRepository(db database.PgxIface, log *zap.Logger) CategoryRepository {
	return &categoryRepository{
		db:     db,
		Logger: log,
	}
}

func (r *categoryRepository) GetAll(page, limit int, all bool) ([]model.Category, int, error) {
	var offset int
	offset = (page - 1) * limit
	
	// Get total data for pagination
	var total int
	countQuery := `SELECT COUNT(*) FROM categories WHERE deleted_at IS NULL`
	err := r.db.QueryRow(context.Background(), countQuery).Scan(&total)
	if err != nil {
		r.Logger.Error("Error query count categories: ", zap.Error(err))
		return nil, 0, err
	}

	// Initiate rows
	var rows pgx.Rows
	
	// Conditional query based on page, limit, and all param
	query := `SELECT id, name, created_at, updated_at FROM categories WHERE deleted_at IS NULL`

	if !all && limit > 0 {
		query += ` LIMIT $1 OFFSET $2`
		rows, err = r.db.Query(context.Background(), query, limit, offset)
	} else {
		rows, err = r.db.Query(context.Background(), query)
	}
	
	if err != nil {
		r.Logger.Error("Error query get all categories: ", zap.Error(err))
		return nil, 0, err
	}
	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		var c model.Category
		err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			r.Logger.Error("Error scan category: ", zap.Error(err))
			return nil, 0, err
		}
		categories = append(categories, c)
	}
	return categories, total, nil
}

func (r *categoryRepository) GetByID(id int) (*model.Category, error) {
	var category model.Category
	query := "SELECT id, name, created_at, updated_at FROM categories WHERE id = $1 AND deleted_at IS NULL"

	err := r.db.QueryRow(context.Background(), query, id).Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt)

	if err == pgx.ErrNoRows {
		r.Logger.Error("Error not found category: ", zap.Error(err))
		return nil, utils.ErrNotFound("category")
	}

	if err != nil {
		r.Logger.Error("Error query get category by id: ", zap.Error(err))
		return nil, err
	}

	return &category, nil
}

func (r *categoryRepository) Create(category model.Category) (*model.Category, error) {
	query := `
		INSERT INTO categories (name, created_at, updated_at)
		VALUES ($1, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(context.Background(), query, category.Name).Scan(&category.ID)
	if err != nil {
		r.Logger.Error("Error query create category: ", zap.Error(err))
		return nil, err
	}

	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	return &category, nil
}

func (r *categoryRepository) Update(id int, c *model.Category) error {
	query := `
		UPDATE categories
		SET name = COALESCE($1, name),
		updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query,
		&c.Name, id,
	)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found category: ", zap.Error(err))
		return utils.ErrNotFound("category")
	}

	if err != nil {
		r.Logger.Error("Error query update category: ", zap.Error(err))
		return err
	}

	return nil
}

func (r *categoryRepository) Delete(id int) error {
	query := `
		UPDATE categories
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(context.Background(), query, id)

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		r.Logger.Error("Error not found category: ", zap.Error(err))
		return utils.ErrNotFound("category")
	}

	if err != nil {
		r.Logger.Error("Error query delete category: ", zap.Error(err))
		return err
	}

	return nil
}