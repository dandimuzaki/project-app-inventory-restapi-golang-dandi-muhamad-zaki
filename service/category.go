package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type CategoryService interface{
	GetAll(page, limit int, all bool) ([]model.Category, *dto.Pagination, error)
	GetByID(id int) (*model.Category, error)
	Create(data dto.CategoryRequest) (*model.Category, error)
	Update(id int, data dto.CategoryRequest) error
	Delete(id int) error
}

type categoryService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewCategoryService(repo repository.Repository, log *zap.Logger) CategoryService {
	return &categoryService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *categoryService) GetAll(page, limit int, all bool) ([]model.Category, *dto.Pagination, error) {
	// Execute repo to get all categories
	categories, total, err := s.Repo.CategoryRepo.GetAll(page, limit, all)
	if err != nil {
		s.Logger.Error("Error get all categories service: ", zap.Error(err))
		return nil, nil, err
	}

	// Calculate total pages
	var totalPages int
	totalPages = utils.TotalPage(limit, total)

	// Create pagination
	var pagination dto.Pagination

	if all {
		pagination = dto.Pagination{
			TotalRecords: total,
		}
	} else {
		pagination = dto.Pagination{
			CurrentPage:  &page,
			Limit:        &limit,
			TotalPages:   &totalPages,
			TotalRecords: total,
		}
	}

	return categories, &pagination, nil
}

func (s *categoryService) GetByID(id int) (*model.Category, error) {
	category, err := s.Repo.CategoryRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get category by id service: ", zap.Error(err))
		return nil, err
	}
	return category, err
}

func (s *categoryService) Create(data dto.CategoryRequest) (*model.Category, error) {
	category := model.Category{
		Name: data.Name,
	}
	newCategory, err := s.Repo.CategoryRepo.Create(category)
	if err != nil {
		s.Logger.Error("Error create category service: ", zap.Error(err))
		return nil, err
	}
	return newCategory, err
}

func (s *categoryService) Update(id int, data dto.CategoryRequest) error {
	category := model.Category{
		Name: data.Name,
	}
	err := s.Repo.CategoryRepo.Update(id, &category)
	if err != nil {
		s.Logger.Error("Error update category service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *categoryService) Delete(id int) error {
	err := s.Repo.CategoryRepo.Delete(id)
	if err != nil {
		s.Logger.Error("Error delete category service: ", zap.Error(err))
		return err
	}
	return nil
}