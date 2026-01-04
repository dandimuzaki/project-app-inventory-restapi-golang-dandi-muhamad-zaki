package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type WarehouseService interface{
	GetAll(page, limit int, all bool) ([]model.Warehouse, *dto.Pagination, error)
	GetByID(id int) (*model.Warehouse, error)
	Create(data dto.WarehouseRequest) (*model.Warehouse, error)
	Update(id int, data dto.WarehouseRequest) error
	Delete(id int) error
}

type warehouseService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewWarehouseService(repo repository.Repository, log *zap.Logger) WarehouseService {
	return &warehouseService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *warehouseService) GetAll(page, limit int, all bool) ([]model.Warehouse, *dto.Pagination, error) {
	// Execute repo to get all warehouses
	warehouses, total, err := s.Repo.WarehouseRepo.GetAll(page, limit, all)
	if err != nil {
		s.Logger.Error("Error get all warehouses service: ", zap.Error(err))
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

	return warehouses, &pagination, nil
}

func (s *warehouseService) GetByID(id int) (*model.Warehouse, error) {
	warehouse, err := s.Repo.WarehouseRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get warehouse by id service: ", zap.Error(err))
		return nil, err
	}
	return warehouse, err
}

func (s *warehouseService) Create(data dto.WarehouseRequest) (*model.Warehouse, error) {
	warehouse := model.Warehouse{
		Name: data.Name,
	}
	newWarehouse, err := s.Repo.WarehouseRepo.Create(warehouse)
	if err != nil {
		s.Logger.Error("Error create warehouse service: ", zap.Error(err))
		return nil, err
	}
	return newWarehouse, err
}

func (s *warehouseService) Update(id int, data dto.WarehouseRequest) error {
	warehouse := model.Warehouse{
		Name: data.Name,
	}
	err := s.Repo.WarehouseRepo.Update(id, &warehouse)
	if err != nil {
		s.Logger.Error("Error update warehouse service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *warehouseService) Delete(id int) error {
	err := s.Repo.WarehouseRepo.Delete(id)
	if err != nil {
		s.Logger.Error("Error delete warehouse service: ", zap.Error(err))
		return err
	}
	return nil
}