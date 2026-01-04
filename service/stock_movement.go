package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type StockService interface{
	GetAll(query dto.StockQuery) ([]model.StockMovement, *dto.Pagination, error)
	GetByID(id int) (*model.StockMovement, error)
	Restock(stock dto.StockRequest) error
	Adjustment(stock dto.StockRequest) error
	Return(stock dto.StockRequest) error
}

type stockService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewStockService(repo repository.Repository, log *zap.Logger) StockService {
	return &stockService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *stockService) GetAll(query dto.StockQuery) ([]model.StockMovement, *dto.Pagination, error) {
	// Execute repo to get all stock movements
	stock, total, err := s.Repo.StockRepo.GetAll(query)
	if err != nil {
		s.Logger.Error("Error get all stock service: ", zap.Error(err))
		return nil, nil, err
	}

	// Calculate total pages
	var totalPages int
	totalPages = utils.TotalPage(query.Limit, total)

	// Create pagination
	var pagination dto.Pagination

	if query.All {
		pagination = dto.Pagination{
			TotalRecords: total,
		}
	} else {
		pagination = dto.Pagination{
			CurrentPage:  &query.Page,
			Limit:        &query.Limit,
			TotalPages:   &totalPages,
			TotalRecords: total,
		}
	}

	return stock, &pagination, nil
}

func (s *stockService) GetByID(id int) (*model.StockMovement, error) {
	stock, err := s.Repo.StockRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get stock movement by id service: ", zap.Error(err))
		return nil, err
	}
	return stock, err
}

func (s *stockService) Restock(stock dto.StockRequest) error {
	err := s.Repo.StockRepo.Restock(stock)
	if err != nil {
		s.Logger.Error("Error restock service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *stockService) Adjustment(stock dto.StockRequest) error {
	err := s.Repo.StockRepo.Adjustment(stock)
	if err != nil {
		s.Logger.Error("Error adjustment service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *stockService) Return(stock dto.StockRequest) error {
	err := s.Repo.StockRepo.Return(stock)
	if err != nil {
		s.Logger.Error("Error return service: ", zap.Error(err))
		return err
	}
	return nil
}