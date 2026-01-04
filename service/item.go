package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type ItemService interface{
	GetAll(q dto.ItemQuery) ([]model.Item, *dto.Pagination, error)
	GetByID(id int) (*model.Item, error)
	Create(data dto.ItemRequest) (*model.Item, error)
	Update(id int, data dto.ItemRequest) error
	Delete(id int) error
}

type itemService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewItemService(repo repository.Repository, log *zap.Logger) ItemService {
	return &itemService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *itemService) GetAll(q dto.ItemQuery) ([]model.Item, *dto.Pagination, error) {
	// Execute repo to get all items
	items, total, err := s.Repo.ItemRepo.GetAll(q)
	if err != nil {
		s.Logger.Error("Error get all items service: ", zap.Error(err))
		return nil, nil, err
	}

	// Calculate total pages
	var totalPages int
	totalPages = utils.TotalPage(q.Limit, total)

	// Create pagination
	var pagination dto.Pagination

	if q.All {
		pagination = dto.Pagination{
			TotalRecords: total,
		}
	} else {
		pagination = dto.Pagination{
			CurrentPage:  &q.Page,
			Limit:        &q.Limit,
			TotalPages:   &totalPages,
			TotalRecords: total,
		}
	}

	return items, &pagination, nil
}

func (s *itemService) GetByID(id int) (*model.Item, error) {
	Item, err := s.Repo.ItemRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get item by id service: ", zap.Error(err))
		return nil, err
	}
	return Item, err
}

func (s *itemService) Create(data dto.ItemRequest) (*model.Item, error) {
	item := model.Item{
		CategoryID: data.CategoryID,
		RackID: data.RackID,
		Name: data.Name,
		Description: data.Description,
		Price: data.Price,
		Unit: data.Unit,
	}
	newItem, err := s.Repo.ItemRepo.Create(item)
	if err != nil {
		s.Logger.Error("Error create item service: ", zap.Error(err))
		return nil, err
	}
	return newItem, err
}

func (s *itemService) Update(id int, data dto.ItemRequest) error {
	item := model.Item{
		CategoryID: data.CategoryID,
		RackID: data.RackID,
		Name: data.Name,
		Description: data.Description,
		Price: data.Price,
		Unit: data.Unit,
	}
	err := s.Repo.ItemRepo.Update(id, &item)
	if err != nil {
		s.Logger.Error("Error update item service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *itemService) Delete(id int) error {
	err := s.Repo.ItemRepo.Delete(id)
	if err != nil {
		s.Logger.Error("Error delete item service: ", zap.Error(err))
		return err
	}
	return nil
}