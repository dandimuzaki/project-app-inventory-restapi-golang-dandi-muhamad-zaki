package service

import (
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type RackService interface{
	GetAll(page, limit int, all bool) ([]model.Rack, *dto.Pagination, error)
	GetByID(id int) (*model.Rack, error)
	Create(data dto.RackRequest) (*model.Rack, error)
	Update(id int, data dto.RackRequest) error
	Delete(id int) error
}

type rackService struct {
	Repo   repository.Repository
	Logger *zap.Logger
}

func NewRackService(repo repository.Repository, log *zap.Logger) RackService {
	return &rackService{
		Repo:   repo,
		Logger: log,
	}
}

func (s *rackService) GetAll(page, limit int, all bool) ([]model.Rack, *dto.Pagination, error) {
	// Execute repo to get all racks
	racks, total, err := s.Repo.RackRepo.GetAll(page, limit, all)
	if err != nil {
		s.Logger.Error("Error get all racks service: ", zap.Error(err))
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

	return racks, &pagination, nil
}

func (s *rackService) GetByID(id int) (*model.Rack, error) {
	rack, err := s.Repo.RackRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get rack by id service: ", zap.Error(err))
		return nil, err
	}
	return rack, err
}

func (s *rackService) Create(data dto.RackRequest) (*model.Rack, error) {
	rack := model.Rack{
		WarehouseID: data.WarehouseID,
		Name: data.Name,
	}
	newRack, err := s.Repo.RackRepo.Create(rack)
	if err != nil {
		s.Logger.Error("Error create rack service: ", zap.Error(err))
		return nil, err
	}
	return newRack, err
}

func (s *rackService) Update(id int, data dto.RackRequest) error {
	rack := model.Rack{
		WarehouseID: data.WarehouseID,
		Name: data.Name,
	}
	err := s.Repo.RackRepo.Update(id, &rack)
	if err != nil {
		s.Logger.Error("Error update rack service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *rackService) Delete(id int) error {
	err := s.Repo.RackRepo.Delete(id)
	if err != nil {
		s.Logger.Error("Error delete rack service: ", zap.Error(err))
		return err
	}
	return nil
}