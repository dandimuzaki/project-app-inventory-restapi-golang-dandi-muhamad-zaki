package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"go.uber.org/zap"
)

type SalesService interface{
	GetAll(query dto.GetSalesQuery) ([]model.Sales, *dto.Pagination, error)
	GetByID(id int) (*model.Sales, error)
	Create(sales model.Sales) (*int, error)
}

type salesService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewSalesService(repo repository.Repository, log *zap.Logger) SalesService {
	return &salesService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *salesService) GetAll(query dto.GetSalesQuery) ([]model.Sales, *dto.Pagination, error) {
	// Execute repo to get all sales
	sales, total, err := s.Repo.SalesRepo.GetAll(query)
	if err != nil {
		s.Logger.Error("Error get all sales service: ", zap.Error(err))
		return nil, nil, err
	}

	// Create pagination
	pagination := dto.Pagination{
		TotalRecords: total,
	}

	return sales, &pagination, nil
}

func (s *salesService) GetByID(id int) (*model.Sales, error) {
	Sales, err := s.Repo.SalesRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get sales by id service: ", zap.Error(err))
		return nil, err
	}
	return Sales, err
}

func (s *salesService) Create(sales model.Sales) (*int, error) {
	newSalesID, err := s.Repo.SalesRepo.Create(sales)
	if err != nil {
		s.Logger.Error("Error create sales service: ", zap.Error(err))
		return nil, err
	}
	return newSalesID, err
}